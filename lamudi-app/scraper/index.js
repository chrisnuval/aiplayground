'use strict';
require('dotenv').config({ path: '../.env' });

const puppeteer = require('puppeteer-extra');
const StealthPlugin = require('puppeteer-extra-plugin-stealth');
const { Pool } = require('pg');
const fs = require('fs');
const path = require('path');

puppeteer.use(StealthPlugin());

const DEBUG = process.argv.includes('--debug');

const pool = new Pool({
  connectionString: process.env.DB_URL || 'postgres://lamudi_user:lamudi_password@localhost:5432/lamudi_db',
});

const BASE_URL = 'https://www.lamudi.com.ph';
// house-for-sale = /buy/pampanga/house/ (Lamudi URL pattern for sale listings)
const START_URL = `${BASE_URL}/buy/pampanga/house/`;

// ── Selectors confirmed from actual Lamudi HTML ────────────────────────────
const CARD_SEL     = '.snippet[data-alternateid]';
const TITLE_SEL    = '.snippet__content__title';
const LOCATION_SEL = '[data-test="snippet-content-location"]';
const PRICE_SEL    = '.snippet__content__price';
const BEDROOMS_SEL = '[data-test="bedrooms-value"]';
const BATHROOMS_SEL= '[data-test="full-bathrooms-value"]';
const AREA_SEL     = '[data-test="area-value"]';        // floor area in sqm
const AMENITY_SEL  = '[data-test="amenity-value"]';     // "Garage" text if present
const DESC_SEL     = '[data-itemdescription="true"]';   // full description with lot area

// ── Helpers ────────────────────────────────────────────────────────────────

function parsePrice(text) {
  if (!text) return null;
  const cleaned = text.replace(/[^\d.]/g, '');
  const val = parseFloat(cleaned);
  return isNaN(val) || val === 0 ? null : val;
}

function parseArea(text) {
  if (!text) return null;
  const cleaned = text.replace(/[^\d.]/g, '');
  const val = parseFloat(cleaned);
  return isNaN(val) || val === 0 ? null : val;
}

/** Extract lot area from the free-text description block.
 *  Matches: "200 square meters - Lot Area" or "200 sqm lot area" etc.
 */
function parseLotAreaFromDesc(desc) {
  if (!desc) return null;
  const m = desc.match(/(\d[\d,.]*)\s*(?:square\s*meters?|sqm|sq\.?\s*m\.?)\s*[-–—]?\s*lot\s*area/i)
         || desc.match(/lot\s*area\s*[-–—:]?\s*(\d[\d,.]*)\s*(?:square\s*meters?|sqm)/i);
  if (!m) return null;
  const val = parseFloat(m[1].replace(/,/g, ''));
  return isNaN(val) || val === 0 ? null : val;
}

// ── Core extract (runs inside page.evaluate) ───────────────────────────────

async function extractListings(page) {
  return page.evaluate((sels) => {
    const { CARD, TITLE, LOC, PRICE, BED, BATH, AREA, AMENITY, DESC, BASE } = sels;
    const cards = Array.from(document.querySelectorAll(CARD));

    return cards.map(card => {
      // URL — first anchor inside the card that points to a property
      const anchor = card.querySelector(`a[href^="/property/"]`);
      const url = anchor ? `${BASE}${anchor.getAttribute('href')}` : null;

      const title    = card.querySelector(TITLE)?.innerText.trim()    || null;
      const location = card.querySelector(LOC)?.innerText.trim()      || null;
      const priceRaw = card.querySelector(PRICE)?.innerText.trim()    || null;
      const bedRaw   = card.querySelector(BED)?.innerText.trim()      || null;
      const bathRaw  = card.querySelector(BATH)?.innerText.trim()     || null;
      const areaRaw  = card.querySelector(AREA)?.innerText.trim()     || null;  // floor area
      const descRaw  = card.querySelector(DESC)?.getAttribute('content') || null;

      // Garage: amenity block contains "Garage" text when present
      const amenities = Array.from(card.querySelectorAll(AMENITY)).map(el => el.innerText.trim());
      const hasGarage = amenities.some(a => /garage|parking/i.test(a));

      // Skip for-rent listings that sneak in (price contains /month)
      const isRent = priceRaw && /month|rent/i.test(priceRaw);

      return {
        title,
        location,
        price_raw: isRent ? null : priceRaw,
        bed_raw: bedRaw,
        bath_raw: bathRaw,
        area_raw: areaRaw,
        desc_raw: descRaw,
        has_garage: hasGarage,
        url,
        is_rent: !!isRent,
      };
    });
  }, {
    CARD: CARD_SEL, TITLE: TITLE_SEL, LOC: LOCATION_SEL,
    PRICE: PRICE_SEL, BED: BEDROOMS_SEL, BATH: BATHROOMS_SEL,
    AREA: AREA_SEL, AMENITY: AMENITY_SEL, DESC: DESC_SEL,
    BASE: BASE_URL,
  });
}

// ── DB upsert ──────────────────────────────────────────────────────────────

async function upsertListing(raw) {
  const price        = parsePrice(raw.price_raw);
  const floorArea    = parseArea(raw.area_raw);
  const lotArea      = parseLotAreaFromDesc(raw.desc_raw);
  const pricePerSqm  = (price && lotArea) ? Math.round(price / lotArea) : null;
  const bedrooms     = raw.bed_raw  ? parseInt(raw.bed_raw,  10) || null : null;
  const bathrooms    = raw.bath_raw ? parseInt(raw.bath_raw, 10) || null : null;
  const garage       = raw.has_garage ? 1 : 0;

  await pool.query(`
    INSERT INTO listings
      (title, price, lot_area_sqm, floor_area_sqm, price_per_sqm,
       bedrooms, bathrooms, garage, url, location, property_type, scraped_at)
    VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,NOW())
    ON CONFLICT (url) DO UPDATE SET
      price          = EXCLUDED.price,
      lot_area_sqm   = EXCLUDED.lot_area_sqm,
      floor_area_sqm = EXCLUDED.floor_area_sqm,
      price_per_sqm  = EXCLUDED.price_per_sqm,
      bedrooms       = EXCLUDED.bedrooms,
      bathrooms      = EXCLUDED.bathrooms,
      garage         = EXCLUDED.garage,
      scraped_at     = NOW()
  `, [
    raw.title, price, lotArea, floorArea, pricePerSqm,
    bedrooms, bathrooms, garage, raw.url,
    raw.location, 'House and Lot',
  ]);
}

// ── Pagination ─────────────────────────────────────────────────────────────

async function goToNextPage(page, currentPageNum) {
  // Lamudi pagination: URL-based ?page=N or anchor with page number
  const nextUrl = await page.evaluate((pageNum) => {
    // Try numbered page links
    const links = Array.from(document.querySelectorAll('a[href*="page"]'));
    const next = links.find(l => {
      const m = l.href.match(/[?&]page=(\d+)/);
      return m && parseInt(m[1]) === pageNum + 1;
    });
    if (next) return next.href;

    // Try rel="next"
    const rel = document.querySelector('link[rel="next"], a[rel="next"]');
    if (rel) return rel.href;

    // Try button/link containing "Next" or "›"
    const all = Array.from(document.querySelectorAll('a, button'));
    const btn = all.find(el => /^\s*(next|›|»)\s*$/i.test(el.innerText));
    if (btn && btn.href) return btn.href;

    return null;
  }, currentPageNum);

  if (!nextUrl) return false;

  await page.goto(nextUrl, { waitUntil: 'domcontentloaded', timeout: 60000 });
  await page.waitForSelector(CARD_SEL, { timeout: 20000 }).catch(() => {});
  return true;
}

// ── Main ───────────────────────────────────────────────────────────────────

async function scrapeLamudi() {
  console.log('Launching browser…');
  const browser = await puppeteer.launch({
    headless: 'new',
    args: ['--no-sandbox', '--disable-setuid-sandbox', '--disable-blink-features=AutomationControlled'],
  });

  const page = await browser.newPage();
  await page.setViewport({ width: 1280, height: 900 });

  let pageNum = 1;
  let totalSaved = 0;

  try {
    console.log(`Navigating to ${START_URL}`);
    // networkidle2 waits for React/JS hydration to finish rendering listings
    await page.goto(START_URL, { waitUntil: 'networkidle2', timeout: 90000 });

    // Always save debug snapshot so we can inspect what loaded
    const ssPath = path.join(__dirname, 'debug-screenshot.png');
    const htPath = path.join(__dirname, 'debug-page.html');
    await page.screenshot({ path: ssPath, fullPage: false });
    fs.writeFileSync(htPath, await page.content());
    if (DEBUG) {
      console.log(`[DEBUG] Screenshot → ${ssPath}`);
      console.log(`[DEBUG] HTML       → ${htPath}`);
    }

    // Check what's on the page before waiting
    const pageTitle = await page.title();
    console.log(`  Page title: "${pageTitle}"`);

    // Try waiting for cards with longer timeout
    const found = await page.waitForSelector(CARD_SEL, { timeout: 20000 })
      .then(() => true)
      .catch(() => false);

    if (!found) {
      // Try fallback: any .snippet element  
      const snippetCount = await page.$$eval('.snippet', els => els.length).catch(() => 0);
      const altCount = await page.$$eval('[data-alternateid]', els => els.length).catch(() => 0);
      console.log(`  .snippet elements: ${snippetCount}, [data-alternateid] elements: ${altCount}`);
      if (snippetCount === 0 && altCount === 0) {
        console.log('  Page did not load listings. Check debug-screenshot.png and debug-page.html');
        return;
      }
    }

    while (true) {
      console.log(`\n--- Scraping page ${pageNum} ---`);

      const count = await page.$$eval(CARD_SEL, els => els.length).catch(() => 0);
      if (count === 0) { console.log('No cards found. Stopping.'); break; }
      console.log(`  Found ${count} listing cards`);

      const rawListings = await extractListings(page);
      let savedThisPage = 0;

      for (const raw of rawListings) {
        if (!raw.url)   { console.log(`  ⚠  Skip (no URL): ${raw.title}`); continue; }
        if (!raw.title) { console.log(`  ⚠  Skip (no title): ${raw.url}`); continue; }
        if (raw.is_rent){ console.log(`  ⚠  Skip for-rent: ${raw.title}`); continue; }

        try {
          await upsertListing(raw);
          const price = parsePrice(raw.price_raw);
          console.log(`  ✔ ${raw.title} | ₱${price ? price.toLocaleString() : 'N/A'} | ${raw.location || ''}`);
          savedThisPage++;
        } catch (err) {
          console.error(`  ✘ DB error for "${raw.title}": ${err.message}`);
        }
      }

      totalSaved += savedThisPage;
      console.log(`  Saved ${savedThisPage}/${rawListings.length} listings from page ${pageNum}`);

      const hasNext = await goToNextPage(page, pageNum);
      if (!hasNext) { console.log('\nNo more pages.'); break; }
      pageNum++;
      await new Promise(r => setTimeout(r, 2500 + Math.random() * 1000));
    }
  } finally {
    await browser.close();
    await pool.end();
    console.log(`\nDone. Total saved/updated: ${totalSaved}`);
  }
}

scrapeLamudi().catch(err => {
  console.error('Fatal scraper error:', err);
  pool.end().catch(() => {});
  process.exit(1);
});

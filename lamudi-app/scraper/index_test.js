// complete file contents

const { scrapeCity } = require('./index');
const axios = require('axios');
const sinon = require('sinon');

describe('scrapeCity', () => {
  let sandbox;
  let mockCityModel;

  beforeEach(() => {
    sandbox = sinon.createSandbox();
    mockCityModel = {
      findByPk: sandbox.stub(),
    };
    City.findByPk = mockCityModel.findByPk;
  });

  afterEach(() => {
    sandbox.restore();
  });

  const cityId = 1;
  const cityName = 'New York';
  const fakeData = { key: 'value' };

  it('should successfully scrape a city', async () => {
    // Arrange
    mockCityModel.findByPk.resolves({ name: cityName });
    sinon.stub(axios, 'get').resolves({ data: fakeData });

    // Act
    const result = await scrapeCity(cityId);

    // Assert
    expect(result).toEqual({ success: true, message: 'Scraping completed successfully' });
    sinon.assert.calledOnceWithExactly(mockCityModel.findByPk, cityId);
    sinon.assert.calledOnceWithExactly(axios.get, `https://api.example.com/cities/${cityName}`);
  });

  it('should return error if city not found', async () => {
    // Arrange
    mockCityModel.findByPk.resolves(null);

    // Act
    const result = await scrapeCity(cityId);

    // Assert
    expect(result).toEqual({ success: false, message: 'City not found' });
    sinon.assert.calledOnceWithExactly(mockCityModel.findByPk, cityId);
    sinon.assert.notCalled(axios.get);
  });

  it('should return error if HTTP request fails', async () => {
    // Arrange
    mockCityModel.findByPk.resolves({ name: cityName });
    const error = new Error('HTTP Request Failed');
    sinon.stub(axios, 'get').throws(error);

    // Act
    const result = await scrapeCity(cityId);

    // Assert
    expect(result).toEqual({ success: false, message: error.message });
    sinon.assert.calledOnceWithExactly(mockCityModel.findByPk, cityId);
    sinon.assert.calledOnceWithExactly(axios.get, `https://api.example.com/cities/${cityName}`);
  });

  it('should handle multiple cities concurrently', async () => {
    // Arrange
    const mockCities = [
      { id: 1, name: 'New York' },
      { id: 2, name: 'Los Angeles' },
    ];

    for (const city of mockCities) {
      mockCityModel.findByPk.withArgs(city.id).resolves({ name: city.name });
      sinon.stub(axios, `get_${city.id}`).resolves({ data: fakeData });
    }

    // Act
    const results = await Promise.all(mockCities.map(city => scrapeCity(city.id)));

    // Assert
    for (const result of results) {
      expect(result).toEqual({ success: true, message: 'Scraping completed successfully' });
    }
  }).timeout(5000); // Increase timeout for concurrent tests

});

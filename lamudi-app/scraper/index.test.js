const assert = require('assert');
const { scrapeLamudi } = require('./index');

describe('scrapeLamudi', function() {
    this.timeout(10000); // Increase timeout for network requests

    it('should return properties data for a specific city', async function() {
        const city = 'manila';
        const maxPages = 2;
        const properties = await scrapeLamudi(city, maxPages);

        assert(Array.isArray(properties));
        assert(properties.length > 0, 'No properties found');

        const firstProperty = properties[0];
        assert(firstProperty.title);
        assert(firstProperty.price);
        assert(firstProperty.location);
    });

    it('should handle errors gracefully', async function() {
        // Use an invalid city to trigger an error
        const city = 'invalid-city';
        try {
            await scrapeLamudi(city);
            assert.fail('Expected error but did not receive one');
        } catch (error) {
            console.log(error); // Log the error for debugging purposes
            assert(error, 'Error should be present');
        }
    });
});

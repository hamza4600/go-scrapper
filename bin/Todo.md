https://roundproxies.com/

Fixed concurrency: Only numWorkers goroutines run simultaneously, no matter how many URLs you have
Buffered channels: Prevent blocking when sending jobs
Per-worker rate limiting: Each worker waits between requests
Graceful shutdown: Channels close cleanly, no goroutine leaks
This is the pattern I use in production. It scales beautifully—handle 10 URLs or 10,000 by adjusting numWorkers.


1. Rotate User Agents
Don't use the same User-Agent for every request:

.dart

final userAgents = [
  'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36',
  'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36',
  'Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36',
];

String getRandomUserAgent() {
  return userAgents[Random().nextInt(userAgents.length)];
}


. Ignoring Memory Usage
When scraping thousands of pages, memory adds up:

.dart

// Bad: Loads everything into memory
final allData = <Map<String, dynamic>>[];
for (var url in urls) {
  final data = await scrapePage(url);
  allData.add(data);
}

// Good: Write to disk incrementally
for (var url in urls) {
  final data = await scrapePage(url);
  await appendToFile(data);
}

Saving Data Efficiently
Once you've scraped data, you need to store it. Here are three common approaches:

JSON Files



2. Parse Only What You Need
we will skip navbar and footr links also 
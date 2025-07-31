const https = require('https');
const fs = require('fs');
const path = require('path');

// --- Server Configuration ---
const PORT = 5500;
const options = {
  // Ensure these paths are correct relative to where you run the script
  key: fs.readFileSync(path.join(__dirname, '../key.pem')),   
  cert: fs.readFileSync(path.join(__dirname, '../cert.pem')) 
};

// --- MIME Type Mapping ---
// A simple map to set the correct Content-Type header for our files
const mimeTypes = {
  '.html': 'text/html',
  '.js': 'application/javascript',
  '.css': 'text/css',
  '.ico': 'image/x-icon', // For favicon, if you add one
};

// --- Create the HTTPS Server ---
https.createServer(options, (req, res) => {
  // Log the request for debugging
  console.log(`Request for: ${req.url}`);

  // Determine the file path from the URL
  // If the URL is '/', serve 'index.html' by default
  const urlPath = req.url === '/' ? '/index.html' : req.url;
  const filePath = path.join(__dirname, urlPath);

  // Get the file extension to determine the MIME type
  const extname = String(path.extname(filePath)).toLowerCase();
  const contentType = mimeTypes[extname] || 'application/octet-stream';

  // Read the requested file
  fs.readFile(filePath, (error, content) => {
    if (error) {
      // If the error is 'File not found', send a 404 response
      if (error.code === 'ENOENT') {
        res.writeHead(404, { 'Content-Type': 'text/plain' });
        res.end('404 Not Found');
      } else {
        // For any other server error, send a 500 response
        res.writeHead(500);
        res.end(`Server Error: ${error.code}`);
      }
    } else {
      // If the file is found, send a 200 OK response with the file content
      res.writeHead(200, { 'Content-Type': contentType });
      res.end(content, 'utf-8');
    }
  });

}).listen(PORT, () => {
  console.log(`✅ API Test Bench server running at https://localhost:${PORT}`);
  console.log('Ensure your API server (e.g., on port 8080) is also running.');
});
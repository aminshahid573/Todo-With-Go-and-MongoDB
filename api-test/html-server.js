const https = require('https');
const fs = require('fs');
const path = require('path');

const options = {
  key: fs.readFileSync('../key.pem'),   // or use same key as your API
  cert: fs.readFileSync('../cert.pem')
};

https.createServer(options, (req, res) => {
  const filePath = path.join(__dirname, 'index.html');
  fs.readFile(filePath, (err, data) => {
    if (err) {
      res.writeHead(500);
      return res.end("Error loading file");
    }
    res.writeHead(200, { 'Content-Type': 'text/html' });
    res.end(data);
  });
}).listen(5500, () => {
  console.log('HTML server running at https://localhost:5500');
});

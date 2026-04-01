#!/usr/bin/env node

const { spawn } = require('child_process');
const path = require('path');
const os = require('os');
const fs = require('fs');

// Determine the binary name based on the OS
const platform = os.platform();
let binaryName = 'easywebui';
if (platform === 'win32') {
    binaryName += '.exe';
}

// Path to the downloaded binary
const binaryPath = path.join(__dirname, 'bin', binaryName);

// Check if the binary exists
if (!fs.existsSync(binaryPath)) {
    console.error(`Error: EasyWebUI binary not found at ${binaryPath}`);
    console.error('Please try reinstalling the package: npm install -g easywebui');
    process.exit(1);
}

// Pass all arguments from the Node script to the Go binary
const args = process.argv.slice(2);

// Spawn the Go binary
const child = spawn(binaryPath, args, {
    stdio: 'inherit', // Pass stdin, stdout, stderr directly to the terminal
    windowsHide: true // Hide the console window on Windows if possible
});

child.on('error', (err) => {
    console.error('Failed to start EasyWebUI:', err);
    process.exit(1);
});

child.on('exit', (code, signal) => {
    if (code !== null) {
        process.exit(code);
    } else if (signal !== null) {
        console.log(`EasyWebUI terminated by signal: ${signal}`);
        process.exit(1);
    }
});

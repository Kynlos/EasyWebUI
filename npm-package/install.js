const os = require('os');
const fs = require('fs');
const path = require('path');
const axios = require('axios');
const tar = require('tar');
const unzipper = require('unzipper');

// Configuration
const REPO_OWNER = 'Kynlos';
const REPO_NAME = 'EasyWebUI';
const BIN_DIR = path.join(__dirname, 'bin');

// Determine OS and Architecture
const platform = os.platform();
const arch = os.arch();

let osName = '';
let archName = '';
let ext = '.tar.gz';

// Map Node.js platform to Go GOOS
switch (platform) {
    case 'win32':
        osName = 'windows';
        ext = '.zip';
        break;
    case 'darwin':
        osName = 'darwin';
        break;
    case 'linux':
        osName = 'linux';
        break;
    default:
        console.error(`Unsupported platform: ${platform}`);
        process.exit(1);
}

// Map Node.js arch to Go GOARCH
switch (arch) {
    case 'x64':
        archName = 'amd64';
        break;
    case 'arm64':
        archName = 'arm64';
        break;
    case 'arm':
        archName = 'arm';
        break;
    default:
        console.error(`Unsupported architecture: ${arch}`);
        process.exit(1);
}

// Construct the expected asset name (e.g., easywebui_windows_amd64.zip)
const assetName = `easywebui_${osName}_${archName}${ext}`;

async function getLatestRelease() {
    try {
        const response = await axios.get(`https://api.github.com/repos/${REPO_OWNER}/${REPO_NAME}/releases/latest`);
        return response.data;
    } catch (error) {
        console.error('Failed to fetch latest release info from GitHub:', error.message);
        process.exit(1);
    }
}

async function downloadAndExtract(url, destDir) {
    console.log(`Downloading EasyWebUI from ${url}...`);

    // Ensure bin directory exists
    if (!fs.existsSync(destDir)) {
        fs.mkdirSync(destDir, { recursive: true });
    }

    const tempFilePath = path.join(destDir, `temp${ext}`);
    const writer = fs.createWriteStream(tempFilePath);

    try {
        const response = await axios({
            url,
            method: 'GET',
            responseType: 'stream'
        });

        response.data.pipe(writer);

        await new Promise((resolve, reject) => {
            writer.on('finish', resolve);
            writer.on('error', reject);
        });

        console.log('Download complete. Extracting...');

        if (ext === '.zip') {
            await fs.createReadStream(tempFilePath)
                .pipe(unzipper.Extract({ path: destDir }))
                .promise();
        } else {
            await tar.x({
                file: tempFilePath,
                cwd: destDir
            });
        }

        // Clean up temp file
        fs.unlinkSync(tempFilePath);

        // Ensure the binary is executable on Unix-like systems
        if (platform !== 'win32') {
            const binaryPath = path.join(destDir, 'easywebui');
            if (fs.existsSync(binaryPath)) {
                fs.chmodSync(binaryPath, 0o755);
            }
        }

        console.log('EasyWebUI installed successfully!');

    } catch (error) {
        console.error('Failed to download or extract:', error.message);
        if (fs.existsSync(tempFilePath)) {
            fs.unlinkSync(tempFilePath);
        }
        process.exit(1);
    }
}

async function main() {
    console.log(`Installing EasyWebUI for ${osName} ${archName}...`);

    const release = await getLatestRelease();
    const asset = release.assets.find(a => a.name === assetName);

    if (!asset) {
        console.error(`Could not find a pre-compiled binary for your system (${assetName}) in the latest release.`);
        console.error('Available assets:', release.assets.map(a => a.name).join(', '));
        process.exit(1);
    }

    await downloadAndExtract(asset.browser_download_url, BIN_DIR);
}

main();

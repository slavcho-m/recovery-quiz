const path = require('path');
const { getDefaultConfig } = require('expo/metro-config');

const config = getDefaultConfig(__dirname);

// The shared API client lives outside this project (and is symlinked by npm).
config.watchFolders = [path.resolve(__dirname, '../packages/api-client')];
// react / react-native always come from mobile/node_modules, never the web's root copy.
config.resolver.nodeModulesPaths = [path.resolve(__dirname, 'node_modules')];

module.exports = config;

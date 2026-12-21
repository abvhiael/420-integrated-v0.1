// Metro must see the exact shared web policies and travel SDK used by the native consumers.
const path = require('node:path');
const { getDefaultConfig } = require('expo/metro-config');
const config = getDefaultConfig(__dirname);
config.watchFolders = [...new Set([...(config.watchFolders || []), path.resolve(__dirname, '../web'), path.resolve(__dirname, '../sdk')])];
module.exports = config;

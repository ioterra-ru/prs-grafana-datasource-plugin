const path = require('path');
const CopyWebpackPlugin = require('copy-webpack-plugin');

const pluginId = 'prs-peresvet-datasource';

module.exports = (_env, argv) => ({
  mode: argv.mode || 'production',
  target: 'web',
  entry: { module: './src/module.ts' },
  output: {
    path: path.resolve(__dirname, 'dist'),
    filename: '[name].js',
    library: { type: 'amd' },
    clean: true,
    publicPath: `public/plugins/${pluginId}/`,
  },
  externals: [
    'lodash',
    'jquery',
    'moment',
    'react',
    'react-dom',
    '@emotion/css',
    '@emotion/react',
    'rxjs',
    'rxjs/operators',
    function ({ request }, callback) {
      if (request && request.startsWith('@grafana/')) {
        return callback(null, `amd ${request}`);
      }
      callback();
    },
  ],
  module: {
    rules: [
      {
        test: /\.tsx?$/,
        use: { loader: 'ts-loader', options: { transpileOnly: true } },
        exclude: /node_modules/,
      },
    ],
  },
  resolve: {
    extensions: ['.ts', '.tsx', '.js'],
  },
  plugins: [
    new CopyWebpackPlugin({
      patterns: [
        { from: 'src/plugin.json', to: '.' },
        { from: 'src/img', to: 'img' },
        { from: 'README.md', to: '.' },
        { from: 'LICENSE', to: '.' },
        { from: 'CHANGELOG.md', to: '.' },
      ],
    }),
  ],
  devtool: argv.mode === 'development' ? 'eval-source-map' : false,
});

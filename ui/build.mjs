// node build.mjs <folder>: builds the interface that the Go server embeds.
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { createHash } from 'node:crypto';
import { gzipSync } from 'node:zlib';
import { build } from 'esbuild';
import less from 'less';
import { colorThemeCSSStyles } from 'framework7/shared/utils.js';

const here = fileURLToPath(new URL('.', import.meta.url));
const out = path.resolve(process.argv[2] ?? path.join(here, '../dist'));
const BUDGET = 160 * 1024; // script and styles, compressed
const target = ['safari16.4', 'chrome111', 'firefox128'];
const at = (p) => path.join(here, p);

// Framework7 makes its colours in the browser, in a style element that our security
// header does not allow. They never change, so they are made here instead.
const COLORS = { primary: '#26336F', red: '#B3261E', yellow: '#E0F224' };
const styles = await less.render(fs.readFileSync(at('src/styles.less'), 'utf8'), { filename: at('src/styles.less'), paths: [at('node_modules')], math: 'always' });
// The same goes for the small font of Framework7's own arrows, which is written inside its
// styles. It becomes a file.
const fonts = [];
const css = `${colorThemeCSSStyles(COLORS)}\n${styles.css}`.replace(/url\(["']data:application\/font-woff[^,]*,\s*([^"']+)["']\)/g, (_, data) => `url("font:${fonts.push(Buffer.from(data, 'base64')) - 1}")`);

let tabbar = false;
const plugin = {
  name: 'dooit',
  setup(b) {
    b.onResolve({ filter: /^styles$/ }, () => ({ path: 'styles', namespace: 'made' }));
    b.onLoad({ filter: /.*/, namespace: 'made' }, () => ({ contents: css, loader: 'css', resolveDir: at('src') }));
    b.onResolve({ filter: /^font:/ }, ({ path: p }) => ({ path: `arrows${p.slice(5)}.woff`, namespace: 'font' }));
    b.onLoad({ filter: /.*/, namespace: 'font' }, ({ path: p }) => ({ contents: fonts[parseInt(p.slice(6), 10)], loader: 'file' }));
    // The ripple of Android sets its size in a style attribute, which is not allowed either.
    b.onLoad({ filter: /touch-ripple-class\.js$/ }, ({ path: p }) => {
      const code = fs.readFileSync(p, 'utf8');
      const contents = code.replace('" style="width:', '" data-style="width:').replace('$el.prepend(ripple.$rippleWaveEl);', 'ripple.$rippleWaveEl[0].style.cssText = ripple.$rippleWaveEl[0].dataset.style; $&');
      if (!contents.includes('data-style="width:') || !contents.includes('.dataset.style')) throw new Error('Framework7 changed its ripple, look at build.mjs');
      return { contents };
    });
    // On an iPhone the tab bar of Framework7 blocks normal taps and works out the tab from
    // where the finger is. Add beside it and the tab that is already open then do nothing,
    // and in some versions of Safari no tab works. Plain links are left in its place.
    b.onLoad({ filter: /toolbar\/tabbar-highlight\.js$/ }, ({ path: p }) => {
      if (!/export const initTabbarHighlight[^]*export const destroyTabbarHighlight/.test(fs.readFileSync(p, 'utf8'))) throw new Error('Framework7 changed its tab bar, look at build.mjs');
      tabbar = true;
      return { contents: 'export const initTabbarHighlight = () => {}; export const destroyTabbarHighlight = () => {};' };
    });
    b.onEnd(() => { if (!tabbar) throw new Error('Framework7 moved its tab bar, look at build.mjs'); });
    b.onLoad({ filter: /shared\/material-colors\.js$/ }, () => ({ contents: 'export const materialColors = () => ({ light: {}, dark: {} });' }));
  },
};

const result = await build({
  absWorkingDir: here,
  entryPoints: [{ in: 'src/main.jsx', out: 'app' }, { in: 'styles', out: 'style' }],
  outdir: path.join(out, 'assets'),
  entryNames: '[name]-[hash]',
  assetNames: '[name]-[hash]',
  bundle: true,
  minify: true,
  metafile: true,
  format: 'esm',
  target,
  jsx: 'automatic',
  jsxImportSource: 'preact',
  alias: { react: 'preact/compat', 'react-dom': 'preact/compat', 'react/jsx-runtime': 'preact/jsx-runtime' },
  define: { 'process.env.NODE_ENV': '"production"' },
  loader: { '.woff2': 'file', '.svg': 'text' },
  legalComments: 'none',
  plugins: [plugin],
});

// This one runs before the page is drawn, so that the wrong colours never show.
const early = await build({ absWorkingDir: here, entryPoints: { theme: 'src/theme.js' }, outdir: path.join(out, 'assets'), entryNames: '[name]-[hash]', minify: true, metafile: true, format: 'iife', target });

const files = [result, early].flatMap((r) => Object.keys(r.metafile.outputs)).map((f) => path.basename(f));
const named = (start, end) => files.find((f) => f.startsWith(start) && f.endsWith(end));
const [js, sheet] = [named('app-', '.js'), named('style-', '.css')];

const html = fs.readFileSync(at('index.html'), 'utf8')
  .replace('{{js}}', `/assets/${js}`).replace('{{css}}', `/assets/${sheet}`).replace('{{theme}}', `/assets/${named('theme-', '.js')}`)
  .replace('{{font}}', `/assets/${named('Inter-', '.woff2')}`);
fs.writeFileSync(path.join(out, 'index.html'), html);
fs.cpSync(at('public'), out, { recursive: true });

// The service worker has every file of the app in it, so a new build is a new worker.
const own = ['/', ...files.map((f) => `/assets/${f}`), ...fs.readdirSync(at('public')).map((f) => `/${f}`)];
const hash = createHash('sha256');
for (const f of own) hash.update(fs.readFileSync(path.join(out, f === '/' ? 'index.html' : f)));
await build({ absWorkingDir: here, entryPoints: ['src/sw.js'], outdir: out, minify: true, format: 'iife', target, define: { BUILD: JSON.stringify({ files: own, version: hash.digest('hex').slice(0, 12) }) } });

const packed = [js, sheet].map((f) => gzipSync(fs.readFileSync(path.join(out, 'assets', f)), { level: 9 }).length);
console.log(`script ${(packed[0] / 1024).toFixed(1)} KB, styles ${(packed[1] / 1024).toFixed(1)} KB, compressed`);
if (packed[0] + packed[1] > BUDGET) {
  console.error('over the 160 KB budget');
  process.exitCode = 1;
}

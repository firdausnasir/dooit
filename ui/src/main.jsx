import Framework7 from 'framework7/lite';
import Checkbox from 'framework7/components/checkbox';
import Dialog from 'framework7/components/dialog';
import Fab from 'framework7/components/fab';
import InfiniteScroll from 'framework7/components/infinite-scroll';
import Input from 'framework7/components/input';
import Panel from 'framework7/components/panel';
import Popup from 'framework7/components/popup';
import Progressbar from 'framework7/components/progressbar';
import PullToRefresh from 'framework7/components/pull-to-refresh';
import Radio from 'framework7/components/radio';
import Sheet from 'framework7/components/sheet';
import Toast from 'framework7/components/toast';
import Toggle from 'framework7/components/toggle';
import Framework7React from 'framework7-react';
import { render } from 'preact';
import './lib/fresh.js';
import { isOffline, load, store } from './lib/store.js';
import { addFiles } from './lib/upload.js';
import { Shell } from './shell.jsx';

Framework7.prototype.setColors = () => {}; // see build.mjs
Framework7.use([Framework7React, Checkbox, Dialog, Fab, InfiniteScroll, Input, Panel, Popup, Progressbar, PullToRefresh, Radio, Sheet, Toast, Toggle]);

// PDFs can also be dropped anywhere on the window.
const root = document.documentElement.classList;
const hasFiles = (e) => e.dataTransfer?.types.includes('Files');
addEventListener('dragover', (e) => {
  if (!hasFiles(e)) return;
  e.preventDefault();
  root.add('dropping');
});
addEventListener('dragleave', (e) => { if (!e.relatedTarget) root.remove('dropping'); });
addEventListener('drop', (e) => {
  if (!hasFiles(e)) return;
  e.preventDefault();
  root.remove('dropping');
  if (store.data && !isOffline()) addFiles(e.dataTransfer.files);
});

// The pages need the numbers for their first drawing, so they wait for them.
load().then(() => render(<Shell />, document.getElementById('app')));

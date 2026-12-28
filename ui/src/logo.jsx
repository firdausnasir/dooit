import { goTo } from './lib/nav.js';

export const Logo = () => <a href="/" class="logo prevent-router" aria-label="dooit, go to Home" onClick={() => goTo('/')}><svg aria-hidden="true" width="24" height="24" viewBox="0 0 26 26"><rect x="1" y="13" width="6" height="11" rx="1.8" /><rect x="10" y="8" width="6" height="16" rx="1.8" /><rect x="19" y="2" width="6" height="22" rx="1.8" /></svg><span>dooit</span></a>;

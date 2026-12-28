// The parts that never move. Phone: the tab bar of Framework7, with Add beside it on an
// iPhone and above it on Android. Desktop: the menu on the left and Add at the top right.
import { useLayoutEffect, useRef } from 'preact/hooks';
import { App, Button, Fab, Link, List, ListItem, Page, Panel, Toolbar, ToolbarPane, View, f7ready } from 'framework7-react';
import { WIDE, goTo, prepare, section, shield, watch } from './lib/nav.js';
import { isOffline, load, redraw, set, store, useStore } from './lib/store.js';
import { addFiles } from './lib/upload.js';
import { Logo } from './logo.jsx';
import { Choose, Icon } from './parts.jsx';
import { Add } from './pages/add.jsx';
import { CardPage, Cards } from './pages/cards.jsx';
import { EditCard } from './pages/edit.jsx';
import { Compare, Home, MonthPage, Statements, Transactions } from './pages/home.jsx';
import { Passwords, Settings, Shops, Transfers } from './pages/settings.jsx';

const MONTH = '/:month(\\d{4}-\\d{2})/';
const routes = [
  { path: '/', component: Home, master: true, detailRoutes: [
    { path: MONTH, component: MonthPage },
    { path: `${MONTH}statements/`, component: Statements },
    { path: `${MONTH}compare/`, component: Compare },
    { path: `${MONTH}all/`, component: Transactions },
    { path: `${MONTH}card/:card/`, component: Transactions },
    { path: `${MONTH}category/:category/`, component: Transactions },
  ] },
  { path: '/cards/', component: Cards, master: true, detailRoutes: [{ path: '/cards/:id/', component: CardPage }] },
  { path: '/settings/', component: Settings, master: true, detailRoutes: [
    { path: '/settings/passwords/', component: Passwords },
    { path: '/settings/shops/', component: Shops },
    { path: '/settings/transfers/', component: Transfers },
  ] },
  { path: '(.*)', redirect: '/' },
];
const PLACES = [['home', '/', 'Home'], ['cards', '/cards/', 'Cards'], ['settings', '/settings/', 'Settings']];
const MODALS = { add: Add, choose: Choose, card: EditCard };

const wide = matchMedia(`(min-width: ${WIDE}px)`);
store.wide = wide.matches;
prepare();
wide.addEventListener('change', () => set({ wide: wide.matches }));

export function Shell() {
  useStore();
  const input = useRef();
  useLayoutEffect(() => f7ready(() => { watch(); redraw(); }), []);
  useLayoutEffect(() => f7ready(shield), [store.wide]);
  if (!store.data) return <main class="away"><h1>Dooit is not answering</h1><p>Check that it is running, then try again.</p><button type="button" onClick={() => load()}>Try again</button></main>;

  const add = () => { if (!isOffline()) input.current.click(); };
  const here = section();
  const Now = store.modal && MODALS[store.modal.name];
  const android = document.documentElement.classList.contains('md');
  return (
    <App name="Dooit" theme={android ? 'md' : 'ios'} routes={routes} navbar={{ iosCenterTitle: !store.wide }} touch={{ tapHold: false }}>
      <Panel left visibleBreakpoint={WIDE} className="menu dark">
        <nav aria-label="Dooit">
          <Logo />
          <List menuList strong>{PLACES.map(([id, to, name]) => <ListItem key={id} link="#" title={name} selected={here === id} aria-current={here === id ? 'page' : undefined} onClick={() => goTo(to)}><Icon slot="media" name={id} /></ListItem>)}</List>
        </nav>
      </Panel>
      <View main role="main" browserHistory browserHistorySeparator="" browserHistoryRoot="" masterDetailBreakpoint={WIDE} iosSwipeBack>
        {store.wide ? <Button fill large round className="add" aria-label="Add statements" onClick={add}><Icon name="plus" />Add</Button> : (
          <Toolbar tabbar icons bottom role="navigation" aria-label="Dooit">
            <ToolbarPane>{PLACES.map(([id, to, name]) => <Link key={id} tabLink href="#" tabLinkActive={here === id} aria-current={here === id ? 'page' : undefined} onClick={() => goTo(to)}><Icon name={id} /><span class="tabbar-label">{name}</span></Link>)}</ToolbarPane>
            {android ? null : <ToolbarPane className="add-pane"><Link href="#" iconOnly className="add" aria-label="Add statements" onClick={add}><Icon name="plus" /></Link></ToolbarPane>}
          </Toolbar>
        )}
        {android && !store.wide ? <Fab position="right-bottom" href="#" className="add" text="Add" aria-label="Add statements" onClick={add}><Icon name="plus" /></Fab> : null}
      </View>
      <input ref={input} type="file" accept="application/pdf,.pdf" multiple hidden onChange={(e) => { addFiles(e.currentTarget.files); e.currentTarget.value = ''; }} />
      {Now ? <Now key={store.modal.name} {...store.modal} /> : null}
    </App>
  );
}

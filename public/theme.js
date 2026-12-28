// Runs before the first drawing, so that the wrong colours never show. "auto" follows the
// device. The choice is kept in the browser, because a phone and a desktop can want
// different ones.
(() => {
    const root = document.documentElement;
    const device = matchMedia('(prefers-color-scheme: dark)');
    const apply = () => {
        const choice = localStorage.getItem('theme');
        const dark = choice ? choice === 'dark' : device.matches;
        root.classList.toggle('dark', dark);
        root.style.colorScheme = dark ? 'dark' : 'light';
        document.querySelector('meta[name=theme-color]').content = dark ? '#080A17' : '#F4F1E8';
    };
    apply();
    device.addEventListener('change', apply);
    addEventListener('storage', apply); // chosen in another tab
    addEventListener('theme', apply); // chosen in Settings

    // An iPhone has its own setting for the size of text. Web pages do not follow it unless
    // they ask: this font has that size, and 17 is the usual one. Android does it by itself.
    if (!/iPhone|iPad|iPod/.test(navigator.userAgent) || !CSS.supports('font', '-apple-system-body')) return;
    const follow = () => {
        root.style.webkitTextSizeAdjust = '100%';
        const probe = root.appendChild(document.createElement('i'));
        probe.style.font = '-apple-system-body';
        const size = parseFloat(getComputedStyle(probe).fontSize);
        probe.remove();
        root.style.webkitTextSizeAdjust = `${Math.round(Math.min(2, Math.max(0.85, size / 17)) * 100)}%`;
    };
    follow();
    document.addEventListener('visibilitychange', () => { if (!document.hidden) follow(); });
})();

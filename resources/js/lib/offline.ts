// The page's side of public/sw.js, which keeps a copy of the screens on this device.
// Browsers allow that on https and localhost only.
export const canKeep = isSecureContext && 'caches' in window;

/** This empty cache means: keep nothing. A worker cannot read the localStorage. */
const OFF = 'keep nothing';

export async function isKeeping() {
    await moved;
    return canKeep && !(await caches.has(OFF));
}

export async function setKeeping(on: boolean) {
    if (on) {
        await caches.delete(OFF);
        return;
    }
    await caches.open(OFF);
    await forgetPages();
}

/** Removes the screens that are kept on this device. The server said: log in first. */
export async function forgetPages() {
    if (!canKeep) return;
    for (const name of await caches.keys()) if (name.startsWith('pages ')) await caches.delete(name);
}

/** Removes everything of the owner's from this device, for logging out. It never fails. */
export async function forget() {
    try {
        await forgetPages();
        if (canKeep) await caches.delete('inbox');
    } catch {
        // A browser that keeps nothing has nothing to remove.
    }
}

/** Earlier versions of the app wrote the choice down somewhere else. */
async function moveChoice() {
    if (!canKeep || localStorage.getItem('offline') !== 'off') return;
    await setKeeping(false);
    localStorage.removeItem('offline');
}
const moved = moveChoice().catch(() => {});

/** The PDFs that another app shared to Dooit. */
export async function takeShared(): Promise<File[]> {
    if (!canKeep || !(await caches.has('inbox'))) return [];
    const box = await caches.open('inbox');
    const files: File[] = [];
    for (const key of await box.keys()) {
        const res = await box.match(key);
        if (res) files.push(new File([await res.blob()], decodeURIComponent(res.headers.get('x-name') ?? 'file.pdf'), { type: 'application/pdf' }));
    }
    await caches.delete('inbox');
    return files;
}

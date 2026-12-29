// The keyboard of a phone lies over the page, and a drawer stands at the bottom of it. So
// the drawer goes to the top of the screen as soon as he types in it, with its buttons
// right under its fields. It stays there until it closes: a button that moves when the
// keyboard goes away is a button that he misses.
import { onUnmounted, ref } from 'vue';

const TYPES = 'textarea, input:not([type="date"], [type="checkbox"], [type="radio"])';

export function useKeyboard() {
    const view = window.visualViewport;
    const typing = ref(false);
    /** How far the visible part of the page starts below its top, in pixels. */
    const top = ref(0);
    /** How much of the page the keyboard covers. */
    const covered = ref(0);
    let field: Element | null = null;

    function measure() {
        if (!view || !typing.value) return;
        // The shade is as high as the page is for a part that is fixed to it.
        const page = document.querySelector('[data-slot="drawer-overlay"]')?.getBoundingClientRect().bottom ?? innerHeight;
        top.value = view.offsetTop;
        covered.value = Math.max(0, page - view.offsetTop - view.height);
        requestAnimationFrame(() => field?.scrollIntoView({ block: 'nearest' }));
    }
    function onFocus(e: FocusEvent) {
        const target = e.target as Element;
        if (!target.matches(TYPES)) return;
        field = target;
        typing.value = true;
        measure();
    }

    view?.addEventListener('resize', measure);
    view?.addEventListener('scroll', measure);
    onUnmounted(() => {
        view?.removeEventListener('resize', measure);
        view?.removeEventListener('scroll', measure);
    });
    return { typing, top, covered, onFocus };
}

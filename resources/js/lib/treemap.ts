// Cuts a rectangle into one box for each size, as close to squares as it can, so that
// every box has room for a word. Sizes come largest first, and the boxes keep that order.

export interface Box {
    x: number;
    y: number;
    w: number;
    h: number;
}

export function treemap(sizes: number[], width: number, height: number): Box[] {
    const total = sizes.reduce((sum, size) => sum + size, 0);
    if (!total || width <= 0 || height <= 0) return [];
    const areas = sizes.map((size) => (size / total) * width * height);
    const out: Box[] = [];
    let [x, y, w, h] = [0, 0, width, height];

    for (let from = 0; from < areas.length;) {
        const short = Math.min(w, h);
        // The worst shape in a strip of boxes laid along the short side.
        const worst = (sum: number, largest: number, smallest: number) => Math.max((short * short * largest) / (sum * sum), (sum * sum) / (short * short * smallest));
        let to = from + 1;
        let sum = areas[from];
        // A strip takes boxes for as long as that makes them squarer.
        while (to < areas.length && worst(sum + areas[to], areas[from], areas[to]) <= worst(sum, areas[from], areas[to - 1])) sum += areas[to++];

        const thick = sum / short;
        let along = 0;
        for (const area of areas.slice(from, to)) {
            const long = area / thick;
            out.push(w >= h ? { x, y: y + along, w: thick, h: long } : { x: x + along, y, w: long, h: thick });
            along += long;
        }
        if (w >= h) [x, w] = [x + thick, w - thick];
        else [y, h] = [y + thick, h - thick];
        from = to;
    }
    return out;
}

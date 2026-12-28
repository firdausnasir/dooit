// What the eyes of the logo do. They shut while a password is typed, and look down at
// one that is shown. Everything else, they watch.
import { ref } from 'vue';

export const gaze = ref<'look' | 'shut' | 'down'>('look');

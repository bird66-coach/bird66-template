import { mount } from 'svelte';
import '../theme/tokens.css';
import '../theme/fonts.css';
import '../theme/base.css';
import Console from './Console.svelte';
import copy from './copy.json';

const target = document.getElementById('root');
if (!target) {
  throw new Error(copy['console.no_root']);
}
mount(Console, { target });

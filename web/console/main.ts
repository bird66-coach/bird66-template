import { mount } from 'svelte';
import '../theme/tokens.css';
import '../theme/fonts.css';
import '../theme/base.css';
import Console from './Console.svelte';

const target = document.getElementById('root');
if (!target) {
  throw new Error('the page has no root element');
}
mount(Console, { target });

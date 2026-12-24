import { mount } from 'svelte';
import '../theme/tokens.css';
import '../theme/fonts.css';
import '../theme/base.css';
import Embed from './Embed.svelte';
import copy from './copy.json';

const target = document.getElementById('root');
if (!target) {
  throw new Error(copy['embed.no_root']);
}
mount(Embed, { target });

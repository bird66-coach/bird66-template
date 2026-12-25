import './arrival'; // first: it takes a sign-in's code out of the address
import { mount } from 'svelte';
import '../theme/tokens.css';
import '../theme/fonts.css';
import '../theme/base.css';
import App from './App.svelte';
import copy from './copy.json';

const target = document.getElementById('root');
if (!target) {
  throw new Error(copy['app.no_root']);
}
mount(App, { target });

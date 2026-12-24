import copy from './copy.json';

// The names of the places and languages the instance sends by their codes. The browser names
// a country and a language; the regions are rows of the copy table. The browser also names
// codes that are not countries, so the instance decides what a country is, and never this.
const rows: Record<string, string> = copy;
const regions = new Intl.DisplayNames(['en'], { type: 'region' });
const languages = new Intl.DisplayNames(['en'], { type: 'language' });

export const country = (code: string) => (code === 'ZZ' ? rows['console.place.unknown'] : (regions.of(code) ?? code));

export const language = (code: string) => languages.of(code) ?? code;

export const region = (code: string) => rows['console.place.' + code] ?? code;

// place names a country, or a region with its country after it.
export const place = (code: string) =>
  code.includes('-') ? region(code) + ', ' + country(code.slice(0, 2)) : country(code);

// placed names the row a finding stands in: by its number, its language or its country.
export function placed(label: string): string {
  if (/^[0-9]+$/.test(label)) {
    return rows['console.refusal.row'] + label;
  }
  return /^[a-z]{2}$/.test(label) ? language(label) : /^[A-Z]{2}$/.test(label) ? country(label) : label;
}

// named is a list of codes with their names, in the order of the names.
export const named = (codes: string[], name: (code: string) => string) =>
  codes.map((code) => ({ code, name: name(code) })).sort((a, b) => a.name.localeCompare(b.name));

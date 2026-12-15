// Square flags from flag-icons (MIT), one file per country, loaded by URL.
const files = import.meta.glob<string>('/node_modules/flag-icons/flags/1x1/*.svg', {
  query: '?url',
  import: 'default',
  eager: true,
});

/** The flag of country (ISO 3166 alpha-2), or undefined when there's none. */
export const flagUrl = (country: string): string | undefined =>
  files[`/node_modules/flag-icons/flags/1x1/${country.toLowerCase()}.svg`];

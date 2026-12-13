/// <reference types="svelte" />
/// <reference types="vite/client" />

declare module 'virtual:design-tokens.css';

/** Every emoji by tab: [tab, [emoji, English name, Indonesian name, search words][]][]. Built by emoji.plugin.ts. */
declare module 'virtual:emoji' {
  const groups: [string, [string, string, string, string][]][];
  export default groups;
}

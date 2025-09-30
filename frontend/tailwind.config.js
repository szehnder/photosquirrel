/** @type {import('tailwindcss').Config} */
export default {
  content: ['./src/**/*.{html,js,svelte,ts}'],
  theme: {
    extend: {
      zIndex: {
        '1000': '1000',
        '990': '990',
      }
    },
  },
  plugins: [],
  important: false, // Don't use !important by default
} 
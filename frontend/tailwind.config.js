/** @type {import('tailwindcss').Config} */
module.exports = {
  content: ['./src/**/*.{js,jsx,ts,tsx}', './App.tsx'],
  presets: [require('nativewind/preset')],
  theme: {
    extend: {
      colors: {
        doodle: {
          maroon: '#8B2A2A',
          cream: '#F4ECE0',
          header: '#EFEAF6',
          pink: '#F3D9D9',
          outline: '#D8C9B8',
        },
      },
      fontFamily: {
        script: ['DancingScript-Bold'],
        serifItalic: ['PlayfairDisplay-Italic'],
      },
    },
  },
  plugins: [],
};

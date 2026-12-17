/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{js,ts,jsx,tsx}'],
  theme: {
    extend: {
      colors: {
        paper: '#FAF9F6',
        surface: '#FFFFFF',
        subtle: '#F3F1EC',
        hairline: '#E2DFD7',
        ink: {
          primary: '#181A1F',
          secondary: '#4B5563',
        },
        accent: {
          primary: '#1E4E8C',
          hover: '#163B6B',
        },
        status: {
          readonlyBg: '#FEF3C7',
          readonlyInk: '#92400E',
          errorBg: '#FEE2E2',
          errorInk: '#991B1B',
        },
      },
      fontFamily: {
        serif: ['"Source Serif 4"', 'Georgia', 'serif'],
        sans: ['"IBM Plex Sans"', 'system-ui', 'sans-serif'],
        mono: ['"IBM Plex Mono"', 'ui-monospace', 'monospace'],
      },
      maxWidth: {
        reading: '68ch',
      },
    },
  },
  plugins: [],
}

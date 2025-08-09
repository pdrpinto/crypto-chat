/** @type {import('tailwindcss').Config} */
export default {
  content: [
    "./index.html",
    "./src/**/*.{js,ts,jsx,tsx}",
  ],
  theme: {
    extend: {
      colors: {
        'metallic-black': '#1a1a1a',
        'deep-black': '#0d0d0d',
        'charcoal': '#2d2d2d',
        'silver': '#c0c0c0',
        'silver-light': '#e5e5e5',
        'silver-dark': '#909090',
        'accent-blue': '#4a90e2',
        'accent-green': '#4ade80',
      },
      fontFamily: {
        'sans': ['Inter', 'system-ui', 'sans-serif'],
      },
      boxShadow: {
        'metallic': '0 4px 15px rgba(192, 192, 192, 0.1)',
        'silver-glow': '0 0 20px rgba(192, 192, 192, 0.3)',
        'inner-metallic': 'inset 0 2px 4px rgba(0, 0, 0, 0.6)',
      },
      borderColor: {
        'silver': '#c0c0c0',
        'silver-dark': '#909090',
      },
      backgroundImage: {
        'metallic-gradient': 'linear-gradient(135deg, #1a1a1a 0%, #2d2d2d 50%, #1a1a1a 100%)',
      }
    },
  },
  plugins: [],
}


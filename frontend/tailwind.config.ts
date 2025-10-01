import type { Config } from 'tailwindcss';

const config: Config = {
  content: [
    './app/**/*.{ts,tsx}',
    './components/**/*.{ts,tsx}',
    './lib/**/*.{ts,tsx}',
    './pages/**/*.{ts,tsx}',
    './src/**/*.{ts,tsx}'
  ],
  theme: {
    extend: {
      colors: {
        background: '#020617',
        surface: 'rgba(15, 23, 42, 0.7)'
      },
      boxShadow: {
        board: '0 14px 35px rgba(15, 23, 42, 0.55)',
        boardHover: '0 18px 40px rgba(15, 23, 42, 0.65)',
        boardDisabled: '0 8px 20px rgba(15, 23, 42, 0.45)'
      }
    }
  },
  plugins: []
};

export default config;

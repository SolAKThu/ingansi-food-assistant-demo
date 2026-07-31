import type { Config } from 'tailwindcss'

export default {
  content: ['./index.html', './src/**/*.{vue,ts}'],
  theme: {
    extend: {
      colors: {
        ink: '#18222d',
        pearl: '#f5f7fa',
      },
    },
  },
  plugins: [],
} satisfies Config

/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{ts,tsx}'],
  theme: {
    extend: {
      colors: {
        // 抖音主色（黑暗主题）
        douyin: {
          bg: '#000000',
          text: '#ffffff',
          dim: 'rgba(255,255,255,0.6)',
          accent: '#fe2c55', // 抖音红
        },
        // 平行宇宙卡片色调
        parallel: {
          violet: '#4b1ea3',
          star: '#7a5cff',
          gold: '#ffd166',
        },
      },
      fontFamily: {
        sans: [
          '"PingFang SC"',
          '"Microsoft YaHei"',
          'system-ui',
          '-apple-system',
          'sans-serif',
        ],
      },
      animation: {
        'pulse-slow': 'pulse 2.5s cubic-bezier(0.4, 0, 0.6, 1) infinite',
      },
    },
  },
  plugins: [],
};

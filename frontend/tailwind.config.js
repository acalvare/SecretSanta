/** @type {import('tailwindcss').Config} */
export default {
    content: [
        "./index.html",
        "./src/**/*.{js,ts,jsx,tsx}",
    ],
    theme: {
        extend: {
            colors: {
                bg: '#0f172a',
                text: '#e2e8f0',
                primary: '#f43f5e',
                secondary: '#6366f1',
                card: '#1e293b',
                input: '#334155',
                border: '#475569',
                success: '#10b981',
            }
        },
    },
    plugins: [],
}

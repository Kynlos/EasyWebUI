import { defineConfig } from 'vitepress'

export default defineConfig({
    title: "EasyWebUI",
    description: "The cross-platform, zero-config LLM UI.",
    themeConfig: {
        nav: [
            { text: 'Home', link: '/' },
            { text: 'Guide', link: '/guide/getting-started' }
        ],

        sidebar: [
            {
                text: 'Introduction',
                items: [
                    { text: 'Getting Started', link: '/guide/getting-started' },
                    { text: 'Architecture', link: '/guide/architecture' }
                ]
            },
            {
                text: 'Features',
                items: [
                    { text: 'Core Chat & Providers', link: '/guide/features/chat-providers' },
                    { text: 'RAG & Tools', link: '/guide/features/rag-tools' },
                    { text: 'Agentic Workflows', link: '/guide/features/agentic-workflows' },
                    { text: 'Plugins & Enterprise', link: '/guide/features/plugins-enterprise' }
                ]
            }
        ],

        socialLinks: [
            { icon: 'github', link: 'https://github.com/easywebui/easywebui' }
        ]
    }
})

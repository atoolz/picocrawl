// @ts-check
import { defineConfig } from 'astro/config';
import starlight from '@astrojs/starlight';

// https://astro.build/config
export default defineConfig({
	site: 'https://andreahlert.github.io',
	base: '/picocrawl',
	integrations: [
		starlight({
			title: 'picocrawl',
			description: 'A tiny single-binary web crawler that turns URLs into LLM-ready Markdown.',
			tagline: 'The web, as Markdown. One static binary.',
			social: [
				{ icon: 'github', label: 'GitHub', href: 'https://github.com/andreahlert/picocrawl' },
			],
			customCss: ['./src/styles/terminal.css'],
			components: {
				ThemeSelect: './src/components/ThemeSelect.astro',
			},
			sidebar: [
				{
					label: 'Getting Started',
					items: [
						{ label: 'Introduction', slug: 'getting-started/introduction' },
						{ label: 'Installation', slug: 'getting-started/installation' },
						{ label: 'Quick Start', slug: 'getting-started/quick-start' },
					],
				},
				{
					label: 'Core',
					items: [
						{ label: 'crawl', slug: 'core/crawl' },
						{ label: 'extract', slug: 'core/extract' },
						{ label: 'Deep Crawling', slug: 'core/deep-crawling' },
						{ label: 'Batch Crawling', slug: 'core/batch' },
						{ label: 'Caching', slug: 'core/caching' },
					],
				},
				{
					label: 'Server',
					items: [
						{ label: 'REST API', slug: 'server/rest-api' },
						{ label: 'MCP Server', slug: 'server/mcp' },
					],
				},
				{
					label: 'Configuration',
					items: [
						{ label: 'Config File', slug: 'config/config-file' },
						{ label: 'Security & SSRF', slug: 'config/security' },
					],
				},
				{
					label: 'Reference',
					items: [
						{ label: 'CLI Reference', slug: 'reference/cli' },
						{ label: 'Architecture', slug: 'reference/architecture' },
						{ label: 'picocrawl vs crawl4ai', slug: 'reference/vs-crawl4ai' },
					],
				},
			],
		}),
	],
});

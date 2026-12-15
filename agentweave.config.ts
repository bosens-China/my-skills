import { defineConfig } from '@agentweave/core'

export default defineConfig({
  outDir: 'dist',
  targets: ['codex', 'claude', 'cursor', 'antigravity', 'pi'],
  copy: ['LICENSE'],
})

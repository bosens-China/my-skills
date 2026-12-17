import { defineConfig } from '@agentweave/core'

export default defineConfig({
  outDir: 'dist',
  targets: ['codex', 'claude', 'cursor', 'antigravity', 'pi'],
  copy: ['LICENSE'],
  exclude: ['**/evals/**'],
  imports: [
    {
      source: 'bosens-China/tc39-atlas',
      include: { skills: ['modernize-ecmascript'] },
    },
  ],
})

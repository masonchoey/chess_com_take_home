import { defineConfig } from '@playwright/test'

// Runs against the real app: `make e2e` starts the whole stack first.
export default defineConfig({
  testDir: 'e2e',
  forbidOnly: true,
  reporter: 'list',
  use: {
    baseURL: process.env.BASE_URL ?? 'http://localhost:8080',
    screenshot: 'only-on-failure',
  },
})

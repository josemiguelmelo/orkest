import { defineConfig } from '@playwright/test';
import base from './playwright.config';

export default defineConfig({
  ...base,
  testMatch: 'task-costs-connected.spec.ts',
  webServer: undefined,
  use: { ...base.use, trace: 'off' },
});

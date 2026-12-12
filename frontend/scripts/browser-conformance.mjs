import assert from 'node:assert/strict'
import { mkdtemp, readFile, rm } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { build } from 'vite'

const { chromium } = await import(process.env.FELUQA_PLAYWRIGHT_MODULE || 'playwright')
const output = await mkdtemp(join(tmpdir(), 'feluqa-browser-'))
let browser
try {
  await build({
    configFile: false, root: fileURLToPath(new URL('../tests/quote', import.meta.url)),
    plugins: [{
      name: 'quote-test-features',
      resolveId(id) { if (id === 'virtual:feluqa/features') return '\0quote-test-features' },
      load(id) { if (id === '\0quote-test-features') return 'export const resolveFeluqaFeature = async () => null;' },
    }],
    base: '/', build: { outDir: output, emptyOutDir: true },
  })
  browser = await chromium.launch({ headless: true, chromiumSandbox: false })
  const page = await browser.newPage()
  const errors = []
  page.on('pageerror', (error) => errors.push(error))
  await page.route('http://feluqa.test/**', async (route) => {
    const path = new URL(route.request().url()).pathname
    if (path === '/quote/select-options/account') {
      const { deps, search } = route.request().postDataJSON()
      if (search === 'stale') await new Promise((resolve) => setTimeout(resolve, 700))
      const label = deps.customer_type === 'business' ? 'Business account' : 'Personal account'
      await route.fulfill({ json: { options: [{ value: deps.customer_type, label: search || label }] } }).catch(() => {})
      return
    }
    if (path === '/quote/actions/review') {
      const { payload } = route.request().postDataJSON()
      if (payload.form.company === 'Test company') {
        await new Promise((resolve) => setTimeout(resolve, 200))
        await route.fulfill({ json: { effects: [{ kind: 'setFormData', data: { company: 'Normalized name' } }] } })
      } else {
        await route.fulfill({ status: 422, json: { errors: { company: ['Check the company name.'] } } })
      }
      return
    }
    const file = path === '/' ? 'index.html' : path.slice(1)
    const type = file.endsWith('.js') ? 'application/javascript' : 'text/html'
    await route.fulfill({ contentType: type, body: await readFile(join(output, file)) })
  })
  await page.goto('http://feluqa.test/')
  const company = page.locator('[name="company"]')
  const customer = page.getByLabel('Customer type', { exact: true })
  const currency = page.getByLabel('Currency', { exact: true })
  const search = page.getByRole('searchbox', { name: 'Search account' })
  await page.getByRole('option', { name: 'Personal account' }).waitFor({ state: 'attached' })
  assert.equal(await company.count(), 0)
  await customer.selectOption('business')
  await company.waitFor()
  assert.equal(await company.getAttribute('required') !== null, true)
  assert.equal(await currency.isDisabled(), true)
  await page.getByRole('option', { name: 'Business account' }).waitFor({ state: 'attached' })
  const stale = page.waitForRequest((request) => request.method() === 'POST' && request.postDataJSON()?.search === 'stale')
  await search.fill('stale')
  await stale
  await search.fill('new')
  await page.getByRole('option', { name: 'new', exact: true }).waitFor({ state: 'attached' })
  await page.waitForTimeout(800)
  assert.equal(await page.getByRole('option', { name: 'stale', exact: true }).count(), 0)
  const review = page.getByRole('button', { name: 'Review quote' })
  await review.click()
  await page.getByText('Check the company name.', { exact: true }).waitFor()
  await page.waitForFunction(() => document.activeElement?.getAttribute('name') === 'company')
  await company.fill('Test company')
  const writing = page.waitForRequest((request) => request.url().endsWith('/actions/review'))
  await review.click()
  await writing
  await company.fill('Newer company name')
  await review.waitFor()
  await page.waitForFunction(() => !document.querySelector('button.fu-button')?.hasAttribute('disabled'))
  assert.equal(await company.inputValue(), 'Newer company name')
  await page.getByRole('button', { name: 'Move down' }).first().click()
  assert.equal(await page.locator('[name="lines.0.product"]').inputValue(), 'Two')
  await page.getByRole('button', { name: 'Remove item' }).first().click()
  assert.equal(await page.locator('[name="lines.0.product"]').inputValue(), 'One')
  await customer.selectOption('person')
  await company.waitFor({ state: 'detached' })
  assert.deepEqual(errors, [])
} finally {
  await browser?.close()
  await rm(output, { recursive: true, force: true })
}
console.log('Quote browser conformance passed.')

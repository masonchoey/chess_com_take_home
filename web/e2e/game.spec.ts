import { expect, test, type Page } from '@playwright/test'

const column = (page: Page, n: number) => page.getByRole('button', { name: `Column ${n},` })
const headline = (page: Page) => page.getByRole('heading', { level: 1 })

/** Plays columns (1-7) in turn, waiting for the server to accept each one. */
async function play(page: Page, columns: number[]) {
  for (const n of columns) {
    const accepted = page.waitForResponse((r) => r.url().endsWith('/moves') && r.ok())
    await column(page, n).click()
    await accepted
  }
}

test('two players play, refresh, win and play again', async ({ page }) => {
  await page.goto('/')
  await page.getByRole('button', { name: 'New game' }).click()
  await expect(headline(page)).toHaveText("Red's turn")

  await play(page, [4, 5, 4])
  await expect(headline(page)).toHaveText("Yellow's turn")

  await page.reload()
  await expect(headline(page)).toHaveText("Yellow's turn")
  await expect(column(page, 4)).toHaveAccessibleName('Column 4, from the bottom: red, red')

  // Leaving through the menu keeps the game, too.
  await page.getByRole('link', { name: 'Menu' }).click()
  await page.getByRole('link', { name: 'Continue last game' }).click()

  await play(page, [5, 4, 5, 4])
  await expect(headline(page)).toHaveText('Red wins')
  await expect(column(page, 1)).toHaveAttribute('aria-disabled', 'true')

  await page.getByRole('button', { name: 'Play again' }).click()
  await expect(headline(page)).toHaveText("Red's turn")
  await expect(column(page, 4)).toHaveAccessibleName('Column 4, empty')
})

test('a failed move can be retried without playing twice', async ({ page }) => {
  await page.goto('/')
  await page.getByRole('button', { name: 'New game' }).click()
  await expect(headline(page)).toHaveText("Red's turn")

  // The server accepts the move, but the reply never arrives.
  await page.route('**/moves', async (route) => {
    await route.fetch()
    await route.abort()
  })
  await column(page, 1).click()
  await expect(page.getByRole('alert')).toContainText("Can't reach the game server.")

  await page.unroute('**/moves')
  await page.getByRole('button', { name: 'Retry' }).click()
  await expect(headline(page)).toHaveText("Yellow's turn")
  await expect(column(page, 1)).toHaveAccessibleName('Column 1, from the bottom: red')
})

test('the board can be played with the keyboard', async ({ page }) => {
  await page.goto('/')
  await page.getByRole('button', { name: 'New game' }).click()
  await column(page, 1).focus()
  await page.keyboard.press('ArrowLeft') // wraps round to the last column
  await page.keyboard.press('Enter')
  await expect(column(page, 7)).toHaveAccessibleName('Column 7, from the bottom: red')
  await expect(column(page, 7)).toBeFocused()
})

test('the hover preview and hand cursor stay put after a click', async ({ page }) => {
  await page.goto('/')
  await page.getByRole('button', { name: 'New game' }).click()
  const preview = page.locator('.landing')

  await play(page, [4])
  await expect(preview).toHaveClass(/yellow/)

  // Clicking a different column blurs the first one. Hold the reply back to
  // check the moment while the move is being sent, too.
  let reply = () => {}
  const held = new Promise<void>((resolve) => (reply = resolve))
  await page.route('**/moves', async (route) => {
    await held
    await route.continue()
  })
  await column(page, 5).click()
  await expect(column(page, 5)).toHaveAttribute('aria-disabled', 'true')
  await expect(column(page, 5)).toHaveCSS('cursor', 'pointer')
  await expect(preview).toHaveClass(/yellow/)

  reply()
  await expect(headline(page)).toHaveText("Red's turn")
  await expect(preview).toHaveClass(/red/)
})

test('an unknown game has its own page', async ({ page }) => {
  await page.goto('/g/00000000-0000-0000-0000-000000000000')
  await expect(headline(page)).toHaveText('Game not found')
})

test.describe('against the computer', () => {
  async function start(page: Page, ...choices: string[]) {
    await page.goto('/')
    for (const choice of ['Computer', ...choices]) {
      await page.getByText(choice, { exact: true }).click()
    }
    await page.getByRole('button', { name: 'New game' }).click()
  }

  test('it replies while input is locked', async ({ page }) => {
    await start(page, 'Hard')
    await expect(headline(page)).toHaveText('Your turn')

    await column(page, 4).click()
    await expect(headline(page)).toHaveText('Thinking…')
    await expect(column(page, 1)).toHaveAttribute('aria-disabled', 'true')
    await expect(column(page, 1)).toHaveCSS('cursor', 'default')
    await expect(page.locator('.landing')).toHaveCount(0)

    await expect(headline(page)).toHaveText('Your turn')
    await expect(page.getByRole('status')).toContainText('Computer played column')
    await expect(page.locator('.disc')).toHaveCount(2)
    await expect(page.locator('.landing')).toHaveCount(1) // still under the pointer
  })

  test('it can go first', async ({ page }) => {
    await start(page, 'Easy', 'Computer first')
    await expect(headline(page)).toHaveText('Your turn')
    await expect(column(page, 4)).toHaveAccessibleName('Column 4, from the bottom: red')
  })

  test('it carries on after a lost reply, and after a refresh', async ({ page }) => {
    await start(page, 'Easy')
    await expect(headline(page)).toHaveText('Your turn')
    await page.route('**/computer-move', (route) => route.abort())

    await column(page, 1).click()
    await expect(page.getByRole('alert')).toContainText("Can't reach the game server.")
    await page.unroute('**/computer-move')
    await page.getByRole('button', { name: 'Retry' }).click()
    await expect(headline(page)).toHaveText('Your turn')
    await expect(page.locator('.disc')).toHaveCount(2)

    await page.route('**/computer-move', (route) => route.abort())
    await column(page, 7).click()
    await expect(page.getByRole('alert')).toBeVisible()
    await page.unroute('**/computer-move')
    await page.reload()
    await expect(headline(page)).toHaveText('Your turn')
    await expect(page.locator('.disc')).toHaveCount(4)
  })
})

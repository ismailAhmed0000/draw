import { device, element, by, waitFor } from 'detox';
import { todayLocal } from '../src/lib/date';

describe('Golden path', () => {
  const email = `detox+${Date.now()}@test.com`;
  const today = todayLocal();

  beforeAll(async () => {
    await device.launchApp();
  });

  it('signs up, draws, saves, sees it on the calendar, and logs out', async () => {
    await element(by.text('Sign up')).tap();
    await element(by.id('name-input')).typeText('Detox Tester');
    await element(by.id('email-input')).typeText(email);
    await element(by.id('password-input')).typeText('supersecret123');
    await element(by.text('Create account')).tap();

    await waitFor(element(by.id('doodle-canvas'))).toBeVisible().withTimeout(10000);
    await element(by.id('doodle-canvas')).swipe('right', 'slow', 0.5);
    await element(by.id('save-button')).tap();

    await element(by.id('tab-calendar')).tap();
    await waitFor(element(by.id(`day-cell-${today}-has-doodle`))).toBeVisible().withTimeout(5000);
    await element(by.id(`day-cell-${today}-has-doodle`)).tap();
    await waitFor(element(by.id('doodle-canvas'))).toBeVisible().withTimeout(5000);

    await element(by.id('menu-trigger')).tap();
    await element(by.text('Log out')).tap();
    await waitFor(element(by.text('Log in'))).toBeVisible().withTimeout(5000);
  });
});

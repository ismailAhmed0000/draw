import { buildCalendarSections, monthsBetween } from '../../src/lib/calendarGrid';

describe('buildCalendarSections', () => {
  it('marks days with a doodle, past days without one, and future days correctly', () => {
    const sections = buildCalendarSections({
      doodleDates: new Set(['2026-08-01', '2026-08-02']),
      months: [{ year: 2026, month: 8 }],
      today: '2026-08-15',
    });
    const cells = sections[0].cells;
    expect(cells[0].state).toBe('has-doodle');
    expect(cells[2].state).toBe('blank-past');
    expect(cells[cells.length - 1].state).toBe('future');
  });

  it('handles a leap-year February correctly', () => {
    const sections = buildCalendarSections({
      doodleDates: new Set(),
      months: [{ year: 2028, month: 2 }],
      today: '2028-03-01',
    });
    expect(sections[0].cells).toHaveLength(29);
  });

  it('returns an empty cell list unaffected when the doodle set is empty', () => {
    const sections = buildCalendarSections({
      doodleDates: new Set(),
      months: [{ year: 2026, month: 8 }],
      today: '2026-08-01',
    });
    expect(sections[0].cells.every((c) => c.state !== 'has-doodle')).toBe(true);
  });
});

describe('monthsBetween', () => {
  it('produces an inclusive ascending list across a year boundary', () => {
    expect(monthsBetween({ year: 2025, month: 11 }, { year: 2026, month: 2 })).toEqual([
      { year: 2025, month: 11 },
      { year: 2025, month: 12 },
      { year: 2026, month: 1 },
      { year: 2026, month: 2 },
    ]);
  });

  it('returns a single month when start equals end', () => {
    expect(monthsBetween({ year: 2026, month: 8 }, { year: 2026, month: 8 })).toEqual([{ year: 2026, month: 8 }]);
  });
});

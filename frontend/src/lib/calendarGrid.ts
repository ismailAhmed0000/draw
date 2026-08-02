import { getDaysInMonth } from 'date-fns';

export type CellState = 'has-doodle' | 'blank-past' | 'future';

export interface DayCellData {
  date: string;
  day: number;
  state: CellState;
}

export interface MonthSection {
  year: number;
  month: number;
  label: string;
  cells: DayCellData[];
}

const MONTH_LABELS = [
  'January',
  'February',
  'March',
  'April',
  'May',
  'June',
  'July',
  'August',
  'September',
  'October',
  'November',
  'December',
];

function pad2(n: number): string {
  return n < 10 ? `0${n}` : `${n}`;
}

export function buildCalendarSections(params: {
  doodleDates: Set<string>;
  months: { year: number; month: number }[];
  today: string;
}): MonthSection[] {
  const { doodleDates, months, today } = params;

  return months.map(({ year, month }) => {
    const daysInMonth = getDaysInMonth(new Date(year, month - 1, 1));
    const cells: DayCellData[] = [];

    for (let day = 1; day <= daysInMonth; day++) {
      const date = `${year}-${pad2(month)}-${pad2(day)}`;
      let state: CellState;
      if (doodleDates.has(date)) {
        state = 'has-doodle';
      } else if (date > today) {
        state = 'future';
      } else {
        state = 'blank-past';
      }
      cells.push({ date, day, state });
    }

    return { year, month, label: MONTH_LABELS[month - 1], cells };
  });
}

export function monthsBetween(
  start: { year: number; month: number },
  end: { year: number; month: number },
): { year: number; month: number }[] {
  const months: { year: number; month: number }[] = [];
  let y = start.year;
  let m = start.month;
  while (y < end.year || (y === end.year && m <= end.month)) {
    months.push({ year: y, month: m });
    m += 1;
    if (m > 12) {
      m = 1;
      y += 1;
    }
  }
  return months;
}

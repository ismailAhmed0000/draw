import { format } from 'date-fns';

export const DATE_FORMAT = 'yyyy-MM-dd';

export function todayLocal(): string {
  return format(new Date(), DATE_FORMAT);
}

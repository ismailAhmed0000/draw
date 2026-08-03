import React, { useMemo } from 'react';
import { ScrollView, View } from 'react-native';
import AppHeader from '../../components/AppHeader';
import MonthSection from '../../components/calendar/MonthSection';
import { useGetDoodleRangeQuery } from '../../store/api/doodleEndpoints';
import { buildCalendarSections, monthsBetween } from '../../lib/calendarGrid';
import { todayLocal } from '../../lib/date';
import { useAppSelector } from '../../store/hooks';
import { Doodle } from '../../types/api';

export default function CalendarScreen() {
  const today = todayLocal();
  const user = useAppSelector((s) => s.auth.user);

  const accountCreated = user ? new Date(user.created_at) : new Date();
  const startYear = accountCreated.getFullYear();
  const startMonth = accountCreated.getMonth() + 1;
  const endYear = Number(today.slice(0, 4));
  const endMonth = Number(today.slice(5, 7));
  const months = useMemo(
    () => monthsBetween({ year: startYear, month: startMonth }, { year: endYear, month: endMonth }),
    [startYear, startMonth, endYear, endMonth],
  );

  const rangeStart = `${startYear}-${String(startMonth).padStart(2, '0')}-01`;
  const { data: doodles = [] } = useGetDoodleRangeQuery({ start: rangeStart, end: today });

  const doodlesByDate = useMemo(() => {
    const map: Record<string, Doodle> = {};
    doodles.forEach((d) => {
      map[d.date] = d;
    });
    return map;
  }, [doodles]);

  const doodleDates = useMemo(() => new Set(doodles.map((d) => d.date)), [doodles]);
  const sections = useMemo(() => buildCalendarSections({ doodleDates, months, today }), [doodleDates, months, today]);

  return (
    <View className="flex-1 bg-doodle-cream">
      <AppHeader />
      <ScrollView contentContainerStyle={{ padding: 16 }}>
        {sections.map((section) => (
          <MonthSection key={`${section.year}-${section.month}`} section={section} doodlesByDate={doodlesByDate} />
        ))}
      </ScrollView>
    </View>
  );
}

import React from 'react';
import { View, Text } from 'react-native';
import { MonthSection as MonthSectionData } from '../../lib/calendarGrid';
import { Doodle } from '../../types/api';
import DayCell from './DayCell';

interface Props {
  section: MonthSectionData;
  doodlesByDate: Record<string, Doodle>;
}

export default function MonthSection({ section, doodlesByDate }: Props) {
  return (
    <View className="mb-6">
      <Text className="font-script text-doodle-maroon text-2xl text-center mb-3">{section.label}</Text>
      <View className="flex-row flex-wrap justify-center">
        {section.cells.map((cell) => (
          <DayCell key={cell.date} cell={cell} doodle={doodlesByDate[cell.date]} />
        ))}
      </View>
    </View>
  );
}

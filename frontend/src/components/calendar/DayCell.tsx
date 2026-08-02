import React from 'react';
import { TouchableOpacity, View } from 'react-native';
import { useNavigation } from '@react-navigation/native';
import { useAppDispatch } from '../../store/hooks';
import { setSelectedDate } from '../../store/canvasSlice';
import { DayCellData } from '../../lib/calendarGrid';
import { Doodle } from '../../types/api';
import DoodleThumbnail from '../doodle/DoodleThumbnail';

interface Props {
  cell: DayCellData;
  doodle?: Doodle;
}

export default function DayCell({ cell, doodle }: Props) {
  const dispatch = useAppDispatch();
  const navigation = useNavigation();
  const disabled = cell.state === 'future';

  function handlePress() {
    if (disabled) return;
    dispatch(setSelectedDate(cell.date));
    navigation.navigate('Doodle' as never);
  }

  return (
    <TouchableOpacity
      testID={`day-cell-${cell.date}-${cell.state}`}
      disabled={disabled}
      onPress={handlePress}
      className={`w-11 h-11 m-1 rounded-lg items-center justify-center ${
        cell.state === 'future' ? 'border border-dashed border-doodle-outline' : 'border border-doodle-outline bg-white'
      }`}
    >
      {cell.state === 'has-doodle' && doodle ? <DoodleThumbnail doodle={doodle} size={32} /> : <View />}
    </TouchableOpacity>
  );
}

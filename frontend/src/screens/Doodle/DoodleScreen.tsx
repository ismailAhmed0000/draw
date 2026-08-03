import React, { useEffect } from 'react';
import { View, Dimensions } from 'react-native';
import AppHeader from '../../components/AppHeader';
import DoodleWordmark from '../../components/DoodleWordmark';
import DoodleCanvas from '../../components/doodle/DoodleCanvas';
import CircleIconButton from '../../components/CircleIconButton';
import { useAppDispatch, useAppSelector } from '../../store/hooks';
import { strokeAdded, undoStroke, canvasCleared, strokesLoaded, setSelectedDate } from '../../store/canvasSlice';
import { useGetDoodleQuery, useUpsertDoodleMutation } from '../../store/api/doodleEndpoints';
import { todayLocal } from '../../lib/date';
import { Stroke } from '../../types/api';

const CANVAS_SIZE = Math.min(Dimensions.get('window').width - 48, 400);

export default function DoodleScreen() {
  const dispatch = useAppDispatch();
  const selectedDate = useAppSelector((s) => s.canvas.selectedDate) ?? todayLocal();
  const strokes = useAppSelector((s) => s.canvas.strokes);

  const { data: existingDoodle } = useGetDoodleQuery(selectedDate);
  const [upsertDoodle, { isLoading: isSaving }] = useUpsertDoodleMutation();

  useEffect(() => {
    dispatch(setSelectedDate(selectedDate));
  }, [dispatch, selectedDate]);

  useEffect(() => {
    dispatch(strokesLoaded(existingDoodle?.data.strokes ?? []));
  }, [dispatch, existingDoodle, selectedDate]);

  function handleStrokeComplete(stroke: Stroke) {
    dispatch(strokeAdded(stroke));
  }

  async function handleSave() {
    await upsertDoodle({
      date: selectedDate,
      data: { canvas: { width: CANVAS_SIZE, height: CANVAS_SIZE, background: '#FFFFFF' }, strokes },
    }).unwrap();
  }

  return (
    <View className="flex-1 bg-doodle-cream">
      <AppHeader />
      <View className="items-center mt-4">
        <DoodleWordmark size="sm" />
      </View>
      <View className="items-center mt-6">
        <DoodleCanvas size={CANVAS_SIZE} strokes={strokes} onStrokeComplete={handleStrokeComplete} />
      </View>
      <View className="flex-row justify-between items-center px-8 mt-6">
        <View className="flex-row gap-3">
          <CircleIconButton icon={'↶'} onPress={() => dispatch(undoStroke())} />
          <CircleIconButton icon={'🗑'} onPress={() => dispatch(canvasCleared())} />
        </View>
        <CircleIconButton icon={'✓'} variant="primary" onPress={handleSave} disabled={isSaving} testID="save-button" />
      </View>
    </View>
  );
}

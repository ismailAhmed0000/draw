import React, { useMemo } from 'react';
import { View, StyleSheet } from 'react-native';
import { Canvas, Path, Skia, SkPath } from '@shopify/react-native-skia';
import { Gesture, GestureDetector } from 'react-native-gesture-handler';
import { useSharedValue, runOnJS } from 'react-native-reanimated';
import { Point, Stroke } from '../../types/api';

const PEN_COLOR = '#1A1A1A';
const PEN_WIDTH = 4;

function pointsToSkPath(points: Point[]): SkPath {
  const path = Skia.Path.Make();
  if (points.length === 0) return path;
  path.moveTo(points[0].x, points[0].y);
  for (let i = 0; i < points.length - 1; i++) {
    const curr = points[i];
    const next = points[i + 1];
    path.quadTo(curr.x, curr.y, (curr.x + next.x) / 2, (curr.y + next.y) / 2);
  }
  const last = points[points.length - 1];
  path.lineTo(last.x, last.y);
  return path;
}

interface Props {
  size: number;
  strokes: Stroke[];
  onStrokeComplete: (stroke: Stroke) => void;
}

export default function DoodleCanvas({ size, strokes, onStrokeComplete }: Props) {
  const currentPoints = useSharedValue<Point[]>([]);
  const strokeStartMs = useSharedValue(0);
  const livePath = useSharedValue<SkPath>(Skia.Path.Make());

  function commitStroke(points: Point[]) {
    if (points.length < 2) return;
    onStrokeComplete({ tool: 'pen', color: PEN_COLOR, width: PEN_WIDTH, points });
  }

  const pan = Gesture.Pan()
    .onBegin((e) => {
      strokeStartMs.value = Date.now();
      currentPoints.value = [{ x: e.x, y: e.y, t: 0, p: 0.5 }];
      livePath.value = pointsToSkPath(currentPoints.value);
    })
    .onChange((e) => {
      currentPoints.value = [...currentPoints.value, { x: e.x, y: e.y, t: Date.now() - strokeStartMs.value, p: 0.5 }];
      livePath.value = pointsToSkPath(currentPoints.value);
    })
    .onEnd(() => {
      const finished = currentPoints.value;
      currentPoints.value = [];
      livePath.value = Skia.Path.Make();
      runOnJS(commitStroke)(finished);
    });

  const savedPaths = useMemo(
    () => strokes.map((s) => ({ path: pointsToSkPath(s.points), color: s.color, width: s.width })),
    [strokes],
  );

  return (
    <View testID="doodle-canvas">
      <GestureDetector gesture={pan}>
        <Canvas style={[styles.canvas, { width: size, height: size }]}>
          {savedPaths.map((sp, i) => (
            <Path key={i} path={sp.path} style="stroke" strokeWidth={sp.width} color={sp.color} strokeCap="round" strokeJoin="round" />
          ))}
          <Path path={livePath} style="stroke" strokeWidth={PEN_WIDTH} color={PEN_COLOR} strokeCap="round" strokeJoin="round" />
        </Canvas>
      </GestureDetector>
    </View>
  );
}

const styles = StyleSheet.create({
  canvas: { backgroundColor: 'transparent' },
});

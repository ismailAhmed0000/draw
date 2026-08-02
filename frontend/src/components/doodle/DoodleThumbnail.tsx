import React from 'react';
import Svg, { Path } from 'react-native-svg';
import { Doodle } from '../../types/api';
import { strokesToSvgPaths } from '../../lib/strokes';

interface Props {
  doodle: Doodle;
  size: number;
}

export default function DoodleThumbnail({ doodle, size }: Props) {
  const paths = strokesToSvgPaths(
    doodle.data.strokes,
    { width: doodle.data.canvas.width, height: doodle.data.canvas.height },
    { width: size, height: size },
  );

  return (
    <Svg width={size} height={size} viewBox={`0 0 ${size} ${size}`}>
      {paths.map((p, i) => (
        <Path key={i} d={p.d} stroke={p.color} strokeWidth={p.width} fill="none" strokeLinecap="round" strokeLinejoin="round" />
      ))}
    </Svg>
  );
}

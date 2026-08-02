import { Point, Stroke } from '../types/api';

export function smoothedSvgPath(points: Point[]): string {
  if (points.length === 0) return '';
  if (points.length === 1) {
    const p = points[0];
    return `M${p.x},${p.y} L${p.x},${p.y}`;
  }

  let d = `M${points[0].x},${points[0].y}`;
  for (let i = 0; i < points.length - 1; i++) {
    const curr = points[i];
    const next = points[i + 1];
    const midX = (curr.x + next.x) / 2;
    const midY = (curr.y + next.y) / 2;
    d += ` Q${curr.x},${curr.y} ${midX},${midY}`;
  }
  const last = points[points.length - 1];
  d += ` L${last.x},${last.y}`;
  return d;
}

export function scalePoints(
  points: Point[],
  from: { width: number; height: number },
  to: { width: number; height: number },
): Point[] {
  const sx = to.width / from.width;
  const sy = to.height / from.height;
  return points.map(p => ({ ...p, x: p.x * sx, y: p.y * sy }));
}

export function strokesToSvgPaths(
  strokes: Stroke[],
  from: { width: number; height: number },
  to: { width: number; height: number },
): { d: string; color: string; width: number }[] {
  return strokes.map(stroke => ({
    d: smoothedSvgPath(scalePoints(stroke.points, from, to)),
    color: stroke.color,
    width: Math.max(1, stroke.width * (to.width / from.width)),
  }));
}

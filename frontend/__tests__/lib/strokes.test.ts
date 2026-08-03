import { scalePoints, smoothedSvgPath, strokesToSvgPaths } from '../../src/lib/strokes';

describe('scalePoints', () => {
  it('rescales points proportionally into the target box', () => {
    const scaled = scalePoints([{ x: 100, y: 200 }], { width: 400, height: 400 }, { width: 40, height: 40 });
    expect(scaled[0]).toMatchObject({ x: 10, y: 20 });
  });
});

describe('smoothedSvgPath', () => {
  it('returns an empty string for no points', () => {
    expect(smoothedSvgPath([])).toBe('');
  });

  it('builds a single-point path as a zero-length line', () => {
    expect(smoothedSvgPath([{ x: 5, y: 5 }])).toBe('M5,5 L5,5');
  });

  it('builds a moveTo+quadTo path for multiple points', () => {
    const d = smoothedSvgPath([
      { x: 0, y: 0 },
      { x: 10, y: 10 },
      { x: 20, y: 0 },
    ]);
    expect(d.startsWith('M0,0')).toBe(true);
    expect(d).toContain('Q');
  });
});

describe('strokesToSvgPaths', () => {
  it('rescales every stroke and its width into the target box', () => {
    const result = strokesToSvgPaths(
      [{ tool: 'pen', color: '#1A1A1A', width: 4, points: [{ x: 0, y: 0 }, { x: 100, y: 100 }] }],
      { width: 200, height: 200 },
      { width: 100, height: 100 },
    );
    expect(result).toHaveLength(1);
    expect(result[0].color).toBe('#1A1A1A');
    expect(result[0].width).toBeCloseTo(2);
  });

  it('clamps very thin rescaled strokes to a 1px minimum so thumbnails stay visible', () => {
    const result = strokesToSvgPaths(
      [{ tool: 'pen', color: '#1A1A1A', width: 4, points: [{ x: 0, y: 0 }] }],
      { width: 200, height: 200 },
      { width: 20, height: 20 },
    );
    expect(result[0].width).toBe(1);
  });
});

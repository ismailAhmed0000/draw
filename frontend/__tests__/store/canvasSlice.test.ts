import reducer, { strokeAdded, undoStroke, canvasCleared, setSelectedDate, strokesLoaded } from '../../src/store/canvasSlice';
import { Stroke } from '../../src/types/api';

const sampleStroke: Stroke = { tool: 'pen', color: '#000', width: 4, points: [{ x: 0, y: 0 }] };

describe('canvasSlice', () => {
  it('adds and undoes strokes', () => {
    let state = reducer(undefined, strokeAdded(sampleStroke));
    expect(state.strokes).toHaveLength(1);
    state = reducer(state, undoStroke());
    expect(state.strokes).toHaveLength(0);
  });

  it('clears all strokes', () => {
    let state = reducer(undefined, strokeAdded(sampleStroke));
    state = reducer(state, strokeAdded(sampleStroke));
    state = reducer(state, canvasCleared());
    expect(state.strokes).toHaveLength(0);
  });

  it('sets the selected date', () => {
    const state = reducer(undefined, setSelectedDate('2026-08-01'));
    expect(state.selectedDate).toBe('2026-08-01');
  });

  it('replaces strokes wholesale when loading an existing doodle', () => {
    let state = reducer(undefined, strokeAdded(sampleStroke));
    state = reducer(state, strokesLoaded([]));
    expect(state.strokes).toHaveLength(0);
  });

  it('undo on an empty stroke list is a no-op, not an error', () => {
    const state = reducer(undefined, undoStroke());
    expect(state.strokes).toHaveLength(0);
  });
});

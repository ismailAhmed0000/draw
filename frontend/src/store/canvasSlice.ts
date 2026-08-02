import { createSlice, PayloadAction } from '@reduxjs/toolkit';
import { Stroke } from '../types/api';

interface CanvasState {
  selectedDate: string | null;
  strokes: Stroke[];
}

const initialState: CanvasState = {
  selectedDate: null,
  strokes: [],
};

const canvasSlice = createSlice({
  name: 'canvas',
  initialState,
  reducers: {
    setSelectedDate(state, action: PayloadAction<string>) {
      state.selectedDate = action.payload;
    },
    strokeAdded(state, action: PayloadAction<Stroke>) {
      state.strokes.push(action.payload);
    },
    strokesLoaded(state, action: PayloadAction<Stroke[]>) {
      state.strokes = action.payload;
    },
    undoStroke(state) {
      state.strokes.pop();
    },
    canvasCleared(state) {
      state.strokes = [];
    },
  },
});

export const {
  setSelectedDate,
  strokeAdded,
  strokesLoaded,
  undoStroke,
  canvasCleared,
} = canvasSlice.actions;
export default canvasSlice.reducer;

export interface Point {
  x: number;
  y: number;
  t?: number;
  p?: number;
}

export interface Stroke {
  tool: 'pen';
  color: string;
  width: number;
  points: Point[];
}

export interface DoodleData {
  canvas: { width: number; height: number; background: string };
  strokes: Stroke[];
}

export interface Doodle {
  id: string;
  date: string;
  data: DoodleData;
  created_at: string;
  updated_at: string;
}

export interface User {
  id: string;
  email: string;
  name: string;
  timezone: string;
  created_at: string;
}

export interface AuthResponse {
  user: User;
  access_token: string;
  refresh_token: string;
  expires_in: number;
}

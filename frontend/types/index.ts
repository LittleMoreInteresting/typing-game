export interface User {
  id: number
  username: string
  email: string
  role: 'user' | 'admin'
}

export interface AuthResponse {
  token: string
  user: User
}

export interface TextItem {
  id: number
  content: string
  difficulty: 'easy' | 'medium' | 'hard'
  tags: string[]
  is_active: boolean
  created_at: string
  updated_at: string
}

export interface Score {
  id: number
  user_id: number
  text_id: number
  wpm: number
  accuracy: number
  duration_ms: number
  error_count: number
  char_count: number
  correct_count: number
  created_at: string
}

export interface LeaderboardEntry {
  rank: number
  user_id: number
  username: string
  wpm: number
  accuracy: number
  score_count: number
}

export interface SubmitScoreRequest {
  text_id: number
  wpm: number
  accuracy: number
  duration_ms: number
  error_count: number
  char_count: number
  correct_count: number
}

export interface PaginatedResponse<T> {
  items: T[]
  total: number
  page: number
  page_size: number
}

export interface GameStats {
  wpm: number
  accuracy: number
  durationMs: number
  errorCount: number
  charCount: number
  correctCount: number
}

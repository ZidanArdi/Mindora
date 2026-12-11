export interface ApiResponse<T = unknown> {
  success: boolean;
  message: string;
  data?: T;
}

export type UserRole = 'user' | 'admin';

export interface UserResponse {
  id: string;
  name: string;
  email: string;
  role: UserRole;
  status: string;
  created_at: string;
  permissions?: string[];
}

export interface AuthResult {
  access_token: string;
  token_type: string;
  expires_in: number;
  user: UserResponse;
}

export interface LoginPayload {
  email: string;
  password: string;
  turnstile_token?: string;
  portal?: 'user' | 'admin';
}

export interface RegisterPayload {
  name: string;
  email: string;
  password: string;
  turnstile_token?: string;
}

export interface UserProfile {
  id: string;
  name: string;
  email: string;
  role: UserRole;
  avatarText: string;
  workspaceName?: string;
}

// =========================================================================
// Phase 2: Core Productivity Types
// =========================================================================

export type TaskPriority = 'low' | 'medium' | 'high' | 'urgent';
export type TaskStatus = 'pending' | 'in_progress' | 'completed' | 'cancelled';

export interface TaskItem {
  id: string;
  user_id?: string;
  title: string;
  description?: string;
  category: string;
  priority?: TaskPriority;
  status?: TaskStatus;
  deadline?: string;
  completed_at?: string;
  created_at?: string;
  updated_at?: string;

  // Backward compatibility fields with prototype/mock UI:
  categoryColor?: string;
  time?: string;
  completed?: boolean;
}

export interface CreateTaskPayload {
  title: string;
  description?: string;
  category?: string;
  priority?: TaskPriority;
  deadline?: string;
}

export interface UpdateTaskPayload {
  title?: string;
  description?: string;
  category?: string;
  priority?: TaskPriority;
  status?: TaskStatus;
  deadline?: string;
}

export type StudySessionStatus = 'active' | 'paused' | 'completed' | 'cancelled';

export interface StudySession {
  id: string;
  user_id: string;
  task_id?: string;
  subject: string;
  duration_seconds: number;
  status: StudySessionStatus;
  started_at: string;
  ended_at?: string;
  created_at: string;
  task?: TaskItem;
}

export interface StudyDailyStats {
  total_completed_seconds: number;
  completed_sessions_count: number;
}

export type FocusSessionType = 'focus' | 'break';
export type FocusSessionStatus = 'active' | 'completed' | 'abandoned';

export interface FocusSession {
  id: string;
  user_id: string;
  task_id?: string;
  session_type: FocusSessionType;
  started_at: string;
  ended_at?: string;
  duration_minutes: number;
  status: FocusSessionStatus;
  interruption_count: number;
  created_at: string;
  updated_at?: string;
  task?: TaskItem;

  // Helper calculation field
  target_minutes?: number;
}

export interface FocusDailyStats {
  completed_focus_minutes: number;
  completed_focus_count: number;
  completed_breaks_count: number;
  total_interruptions: number;
}

export interface LifestyleRecord {
  id: string;
  user_id: string;
  record_date: string;
  sleep_hours?: number;
  phone_usage_hours?: number;
  social_media_hours?: number;
  youtube_hours?: number;
  gaming_hours?: number;
  coffee_intake_mg?: number;
  exercise_minutes?: number;
  stress_level?: number;
  notes?: string;
  created_at: string;
  updated_at: string;
}

export interface UpsertLifestylePayload {
  record_date: string;
  sleep_hours?: number;
  phone_usage_hours?: number;
  social_media_hours?: number;
  youtube_hours?: number;
  gaming_hours?: number;
  coffee_intake_mg?: number;
  exercise_minutes?: number;
  stress_level?: number;
  notes?: string;
}

export interface DashboardSummary {
  total_tasks: number;
  completed_tasks: number;
  pending_tasks: number;
  in_progress_tasks: number;
  completion_percentage: number;
  total_study_seconds: number;
  total_study_formatted: string;
  completed_study_sessions: number;
  completed_focus_minutes: number;
  completed_focus_count: number;
  completed_breaks_count: number;
  total_interruptions: number;
  recent_tasks: TaskItem[];
  upcoming_deadlines: TaskItem[];
  today_lifestyle_logged: boolean;
  today_lifestyle?: LifestyleRecord;
}

export interface NavCategory {
  id: string;
  name: string;
  color: string;
  count?: number;
}

export interface WorkspaceItem {
  id: string;
  name: string;
  iconType: 'palette' | 'hash' | 'folder';
}

export interface UpcomingSchedule {
  id: string;
  title: string;
  timeRange: string;
  description?: string;
  type?: 'meeting' | 'study' | 'review';
}

export interface KPICardData {
  id: string;
  title: string;
  value: string;
  change: string;
  isPositive: boolean;
  badgeText?: string;
  iconType: 'users' | 'tasks' | 'rate' | 'workspaces';
}

export interface ActivityItem {
  id: string;
  title: string;
  meta: string;
  type: 'member_joined' | 'tasks_completed' | 'workspace_created' | 'permissions_updated';
}

export interface TeamMember {
  id: string;
  name: string;
  email: string;
  avatarText: string;
  role: 'Super admin' | 'Admin' | 'Manager' | 'Member';
  tasksCompleted: number;
  status: 'Active' | 'Away' | 'Inactive';
}

export interface ProductivityChartData {
  day: string;
  completed: number;
  created: number;
}

// =============================================================================
// Phase 3: Machine Learning & Productivity Analytics Types
// =============================================================================

export interface ScoreContributingFactor {
  feature: string;
  label: string;
  value_display: string;
  impact_points: number;
  direction: 'positive' | 'negative' | 'neutral';
  is_recorded: boolean;
  summary: string;
}

export interface ScoreInterpretation {
  score: number;
  category: string;
  category_key: 'very_high' | 'good' | 'fair' | 'needs_attention' | 'low' | string;
  range_label: string;
  category_meaning: string;
  interpretation_basis: string;
  contributing_factors: ScoreContributingFactor[];
  action_suggestions: string[];
}

export type LLMInterpretationStatus = 'pending' | 'completed' | 'failed';

export interface LLMRecommendationItem {
  title: string;
  message: string;
  explanation: string;
  category: string;
  priority: RecommendationPriority;
}

export interface ProductivityPrediction {
  id: string;
  user_id: string;
  predicted_score: number;
  productivity_category?: string;
  model_version: string;
  algorithm?: string;
  study_hours: number;
  sleep_hours?: number;
  phone_usage_hours?: number;
  stress_level?: number;
  features_snapshot?: Record<string, unknown> | string;
  prediction_date: string;
  disclaimer?: string;
  created_at: string;
  prediction_state?: 'baseline' | 'personalized';
  state_label?: string;
  state_description?: string;
  is_baseline?: boolean;
  unrecorded_features?: string[];
  interpretation?: ScoreInterpretation;
  llm_status?: LLMInterpretationStatus;
  llm_interpretation?: string;
  llm_recommendations?: LLMRecommendationItem[];
  llm_model?: string;
  llm_error?: string;
  llm_generated_at?: string;
  llm_attempts?: number;
  linked_recommendations?: RecommendationItem[];
}

export interface PredictionInput {
  date?: string;
  timezone?: string;
  study_hours?: number;
  sleep_hours?: number;
  phone_usage_hours?: number;
  stress_level?: number;
}

export interface PredictionHistoryResponse {
  items: ProductivityPrediction[];
  total: number;
  page: number;
  limit: number;
  total_pages: number;
  model_version: string;
  disclaimer: string;
}

export interface DailyAnalytics {
  date: string;
  total_study_seconds: number;
  total_study_formatted: string;
  total_focus_minutes: number;
  total_break_minutes: number;
  completed_study_sessions: number;
  completed_focus_count: number;
  completed_breaks_count: number;
  total_interruptions: number;
  completed_tasks_count: number;
  lifestyle?: LifestyleRecord;
  latest_prediction?: ProductivityPrediction;
}

export interface DailyMetricPoint {
  date: string;
  study_duration_hours: number;
  focus_duration_hours: number;
  break_duration_hours: number;
  completed_tasks_count: number;
  sleep_hours?: number;
  phone_usage_hours?: number;
  stress_level?: number;
}

export interface WeeklyAnalytics {
  start_date: string;
  end_date: string;
  total_study_seconds: number;
  total_study_formatted: string;
  total_focus_minutes: number;
  total_break_minutes: number;
  total_completed_tasks: number;
  study_consistency_percentage: number;
  daily_points: DailyMetricPoint[];
  average_sleep_hours?: number;
  average_phone_usage_hours?: number;
  average_stress_level?: number;
}

export interface MonthlyAnalytics {
  start_date: string;
  end_date: string;
  total_study_seconds: number;
  total_study_formatted: string;
  total_focus_minutes: number;
  total_break_minutes: number;
  total_completed_tasks: number;
  study_consistency_percentage: number;
  daily_points: DailyMetricPoint[];
  average_sleep_hours?: number;
  average_phone_usage_hours?: number;
  average_stress_level?: number;
}

export interface AnalyticsSummary {
  today_study_seconds: number;
  today_study_formatted: string;
  today_focus_minutes: number;
  today_completed_tasks: number;
  week_study_seconds: number;
  week_study_formatted: string;
  week_focus_minutes: number;
  week_completed_tasks: number;
  study_consistency_percentage: number;
  latest_prediction?: ProductivityPrediction;
  today_lifestyle_logged: boolean;
  active_study_session?: StudySession;
  active_focus_session?: FocusSession;
}

// =========================================================================
// Phase 4: Personalized Productivity Recommendation Engine Types
// =========================================================================

export type RecommendationPriority = 'critical' | 'high' | 'medium' | 'low';
export type RecommendationStatus = 'pending' | 'scheduled' | 'dismissed' | 'completed' | 'expired' | 'invalidated';

export interface RecommendationItem {
  id: string;
  user_id: string;
  prediction_id?: string;
  rule_id: string;
  category: string;
  priority: RecommendationPriority;
  title: string;
  message: string;
  explanation: string;
  evidence: Record<string, unknown>;
  action_route?: string;
  action_label?: string;
  status: RecommendationStatus;
  evaluation_period_start: string;
  evaluation_period_end: string;
  evaluation_key: string;
  dismissed_until?: string;
  valid_until: string;
  created_at: string;
  updated_at: string;
}

export interface RecommendationSummary {
  active_count: number;
  scheduled_count?: number;
  completed_count: number;
  dismissed_count: number;
  expired_count: number;
  invalidated_count: number;
  total_count: number;
}

export interface RecommendationsResponse {
  items: RecommendationItem[];
  history?: RecommendationItem[];
  summary?: RecommendationSummary;
  total: number;
  user_data_tier: string;
  latest_prediction?: ProductivityPrediction;
  analysis_history?: ProductivityPrediction[];
  generated_at: string;
}

export type CalendarEventType = 'lecture' | 'study' | 'deadline' | 'meeting' | 'recommendation';

export interface CalendarEventDTO {
  id: string;
  user_id: string;
  recommendation_id?: string;
  title: string;
  description?: string;
  event_type: CalendarEventType;
  date: string; // YYYY-MM-DD in requested timezone (Asia/Jakarta)
  start_time: string; // HH:MM
  end_time: string; // HH:MM
  time_range: string; // "HH:MM - HH:MM WIB"
  start_at: string;
  end_at: string;
  timezone: string;
  created_at: string;
  updated_at: string;
}

export interface CreateCalendarEventPayload {
  title: string;
  description?: string;
  event_type: CalendarEventType;
  date: string;
  start_time: string;
  end_time: string;
  timezone?: string;
}

export interface UpdateCalendarEventPayload {
  title: string;
  description?: string;
  event_type: CalendarEventType;
  date: string;
  start_time: string;
  end_time: string;
  timezone?: string;
}

export interface ScheduleRecommendationPayload {
  title?: string;
  description?: string;
  event_type?: CalendarEventType;
  date: string;
  start_time: string;
  end_time: string;
  timezone?: string;
}

export interface ScheduleRecommendationResult {
  event: CalendarEventDTO;
  recommendation: RecommendationItem;
}

// =========================================================================
// Phase 5: Groq LLM Academic Productivity Coach Types
// =========================================================================

export interface AIResponseData {
  reply: string;
  model: string;
  tokens_used?: number;
}

export interface AIChatMessage {
  id: string;
  sender: 'user' | 'assistant';
  content: string;
  timestamp: string;
  tokensUsed?: number;
}




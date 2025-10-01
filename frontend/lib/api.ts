import type {
  ApiErrorShape,
  ApiResult,
  GameState,
  GuessResponse,
  ParticipantRole,
  Team
} from './types';

const defaultBaseUrl = (process.env.NEXT_PUBLIC_API_BASE_URL ?? '').trim();

const normalizeBaseUrl = (input: string) => {
  if (!input) {
    if (!defaultBaseUrl) {
      throw new Error('API base URL が設定されていません');
    }
    return defaultBaseUrl.replace(/\/$/, '');
  }
  return input.replace(/\/$/, '');
};

interface RequestOptions extends RequestInit {
  baseUrl?: string;
}

async function request<T>(path: string, options: RequestOptions = {}): Promise<ApiResult<T>> {
  try {
    const { baseUrl, ...init } = options;
    const base = normalizeBaseUrl(baseUrl ?? '');
    const url = `${base}${path.startsWith('/') ? path : `/${path}`}`;
    const response = await fetch(url, {
      ...init,
      headers: {
        'Content-Type': 'application/json',
        ...(init.headers ?? {})
      }
    });

    const text = await response.text();
    const parseJSON = () => {
      if (!text) return undefined;
      try {
        return JSON.parse(text) as unknown;
      } catch (error) {
        return undefined;
      }
    };
    const data = parseJSON();

    if (!response.ok) {
      const apiError = data as ApiErrorShape | undefined;
      return {
        ok: false,
        error: apiError?.error?.message ?? `HTTP ${response.status}`,
        code: apiError?.error?.code,
        status: response.status
      };
    }

    return {
      ok: true,
      value: (data as T) ?? (undefined as unknown as T)
    };
  } catch (error) {
    return {
      ok: false,
      error: error instanceof Error ? error.message : 'unknown_error'
    };
  }
}

export interface CreateRoomPayload {
  roomId?: string;
  seed?: number;
}

export const createRoom = (payload: CreateRoomPayload, baseUrl?: string) =>
  request<{ state: GameState }>('/rooms', {
    method: 'POST',
    body: JSON.stringify(payload),
    baseUrl
  });

export const getRoom = (roomId: string, baseUrl?: string) =>
  request<{ state: GameState }>(`/rooms/${roomId}`, {
    method: 'GET',
    baseUrl
  });

export interface JoinRoomPayload {
  id: string;
  name: string;
  team: Team;
  role: ParticipantRole;
}

export const joinRoom = (roomId: string, payload: JoinRoomPayload, baseUrl?: string) =>
  request<{ state: GameState }>(`/rooms/${roomId}/participants`, {
    method: 'POST',
    body: JSON.stringify(payload),
    baseUrl
  });

export interface SubmitHintPayload {
  actorId: string;
  word: string;
  count: number;
}

export const submitHint = (roomId: string, payload: SubmitHintPayload, baseUrl?: string) =>
  request<{ state: GameState }>(`/rooms/${roomId}/hint`, {
    method: 'POST',
    body: JSON.stringify(payload),
    baseUrl
  });

export interface SubmitGuessPayload {
  actorId: string;
  word: string;
}

export const submitGuess = (roomId: string, payload: SubmitGuessPayload, baseUrl?: string) =>
  request<GuessResponse>(`/rooms/${roomId}/guess`, {
    method: 'POST',
    body: JSON.stringify(payload),
    baseUrl
  });

export interface EndTurnPayload {
  actorId: string;
}

export const endTurn = (roomId: string, payload: EndTurnPayload, baseUrl?: string) =>
  request<{ state: GameState }>(`/rooms/${roomId}/end-turn`, {
    method: 'POST',
    body: JSON.stringify(payload),
    baseUrl
  });

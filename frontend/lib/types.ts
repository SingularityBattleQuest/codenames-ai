export type Team = 'red' | 'blue';

export type CardAffiliation =
  | 'red_agent'
  | 'blue_agent'
  | 'bystander'
  | 'assassin';

export interface Card {
  word: string;
  affiliation: CardAffiliation;
  revealed: boolean;
}

export type GamePhase =
  | 'waiting_for_hint'
  | 'waiting_for_guess'
  | 'complete';

export interface Hint {
  word: string;
  count: number;
  remainingGuesses: number;
  givenBy: string;
  givenAt: string;
}

export type ParticipantRole = 'spymaster' | 'operator';

export interface Participant {
  id: string;
  name: string;
  team: Team;
  role: ParticipantRole;
  joinedAt: string;
}

export interface GameState {
  roomId: string;
  seed: number;
  board: Card[];
  phase: GamePhase;
  currentTurn: Team;
  hint?: Hint;
  redRemaining: number;
  blueRemaining: number;
  winner?: Team;
  participants: Record<string, Participant>;
  version: number;
  createdAt: string;
  updatedAt: string;
}

export interface GuessOutcome {
  cardRevealed: Card;
  turnEnded: boolean;
}

export interface GuessResponse {
  state: GameState;
  outcome: GuessOutcome;
}

export interface ApiErrorShape {
  error: {
    code: string;
    message: string;
  };
}

export type ApiResult<T> =
  | {
      ok: true;
      value: T;
    }
  | {
      ok: false;
      error: string;
      code?: string;
      status?: number;
    };

'use client';

import { useCallback, useEffect, useMemo, useState, type FormEvent } from 'react';

import GameBoard from './components/GameBoard';
import ParticipantsPanel from './components/ParticipantsPanel';
import { useLocalStorage, useLocalStorageJson } from './hooks/useLocalStorage';
import {
  CreateRoomPayload,
  EndTurnPayload,
  JoinRoomPayload,
  SubmitGuessPayload,
  SubmitHintPayload,
  createRoom,
  endTurn,
  getRoom,
  joinRoom,
  submitGuess,
  submitHint
} from '@/lib/api';
import type { ApiResult, GameState, ParticipantRole, Team } from '@/lib/types';

interface ParticipantFormState {
  id: string;
  name: string;
  team: Team;
  role: ParticipantRole;
}

interface HintFormState {
  word: string;
  count: number;
}

const PARTICIPANT_STORAGE_KEY = 'codenames.participant';
const API_BASE_STORAGE_KEY = 'codenames.apiBaseUrl';
const ROOM_ID_STORAGE_KEY = 'codenames.activeRoomId';

const defaultParticipant: ParticipantFormState = {
  id: '',
  name: '',
  team: 'red',
  role: 'operator'
};

const defaultHint: HintFormState = {
  word: '',
  count: 1
};

const phaseText: Record<string, string> = {
  waiting_for_hint: 'ヒント待ち',
  waiting_for_guess: '推理フェーズ',
  complete: 'ゲーム終了'
};

const teamText: Record<Team, string> = {
  red: '赤チーム',
  blue: '青チーム'
};

function apiErrorMessage<T>(result: ApiResult<T>): string | null {
  if (result.ok) return null;
  const detail = result.code ? `${result.error} (${result.code})` : result.error;
  return detail;
}

export default function HomePage() {
  const [apiBaseUrl, setApiBaseUrl] = useLocalStorage(API_BASE_STORAGE_KEY, 'http://localhost:8080');
  const [activeRoomId, setActiveRoomId] = useLocalStorage(ROOM_ID_STORAGE_KEY, '');
  const [participantForm, setParticipantForm] = useLocalStorageJson<ParticipantFormState>(
    PARTICIPANT_STORAGE_KEY,
    defaultParticipant
  );
  const [hintForm, setHintForm] = useState<HintFormState>(defaultHint);
  const [createRoomForm, setCreateRoomForm] = useState<{ roomId: string; seed: string }>({
    roomId: '',
    seed: ''
  });
  const [roomState, setRoomState] = useState<GameState | null>(null);
  const [statusMessage, setStatusMessage] = useState<string | null>(null);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);
  const [busyAction, setBusyAction] = useState<string | null>(null);
  const [isPolling, setIsPolling] = useState(false);
  const [lastUpdated, setLastUpdated] = useState<number | null>(null);

  const selfParticipant = useMemo(() => {
    if (!participantForm.id || !roomState) {
      return null;
    }
    return roomState.participants[participantForm.id] ?? null;
  }, [participantForm.id, roomState]);

  const canSubmitHint = Boolean(
    roomState &&
      participantForm.id &&
      participantForm.role === 'spymaster' &&
      roomState.phase === 'waiting_for_hint' &&
      selfParticipant &&
      selfParticipant.team === roomState.currentTurn
  );

  const canGuess = Boolean(
    roomState &&
      participantForm.id &&
      participantForm.role === 'operator' &&
      roomState.phase === 'waiting_for_guess' &&
      selfParticipant &&
      selfParticipant.team === roomState.currentTurn
  );

  const canEndTurn = canGuess;

  const winnerText = roomState?.winner ? `${teamText[roomState.winner]}の勝利！` : null;

  const handleApiResult = useCallback(<T,>(result: ApiResult<T>, onSuccess?: (value: T) => void) => {
    if (result.ok) {
      setErrorMessage(null);
      if (onSuccess) {
        onSuccess(result.value);
      }
      return true;
    }
    const message = apiErrorMessage(result) ?? 'エラーが発生しました';
    setErrorMessage(message);
    return false;
  }, []);

  const fetchRoom = useCallback(
    async (roomId: string) => {
      if (!roomId) {
        setRoomState(null);
        return;
      }
      setIsPolling(true);
      const result = await getRoom(roomId, apiBaseUrl);
      handleApiResult(result, (payload) => {
        setRoomState(payload.state);
        setLastUpdated(Date.now());
      });
      setIsPolling(false);
    },
    [apiBaseUrl, handleApiResult]
  );

  useEffect(() => {
    if (!activeRoomId) {
      setRoomState(null);
      return;
    }
    void fetchRoom(activeRoomId);
  }, [activeRoomId, fetchRoom]);

  useEffect(() => {
    if (!activeRoomId) {
      return;
    }
    const poll = () => {
      void fetchRoom(activeRoomId);
    };
    const timer = window.setInterval(poll, 2500);
    return () => window.clearInterval(timer);
  }, [activeRoomId, fetchRoom]);

  const showStatus = useCallback((message: string) => {
    setStatusMessage(message);
    window.setTimeout(() => setStatusMessage(null), 4000);
  }, []);

  const withAction = useCallback(
    async <T,>(
      action: string,
      task: () => Promise<ApiResult<T>>,
      onSuccess?: (value: T) => void,
      successMessage?: string
    ) => {
      setBusyAction(action);
      try {
        const result = await task();
        const ok = handleApiResult(result, onSuccess);
        if (ok && successMessage) {
          showStatus(successMessage);
        }
      } finally {
        setBusyAction(null);
      }
    },
    [handleApiResult, showStatus]
  );

  const onCreateRoom = useCallback(
    (event: FormEvent<HTMLFormElement>) => {
      event.preventDefault();
      if (!apiBaseUrl) {
        setErrorMessage('APIベースURLを入力してください');
        return;
      }
      const payload: CreateRoomPayload = {};
      if (createRoomForm.roomId.trim()) {
        payload.roomId = createRoomForm.roomId.trim();
      }
      if (createRoomForm.seed.trim()) {
        const seedValue = Number(createRoomForm.seed.trim());
        if (!Number.isFinite(seedValue)) {
          setErrorMessage('シード値は数値で入力してください');
          return;
        }
        payload.seed = seedValue;
      }

      void withAction(
        'ルーム作成',
        () => createRoom(payload, apiBaseUrl),
        (response) => {
          setRoomState(response.state);
          setActiveRoomId(response.state.roomId);
          setLastUpdated(Date.now());
          showStatus(`ルーム ${response.state.roomId} を作成しました`);
        }
      );
    },
    [apiBaseUrl, createRoomForm.roomId, createRoomForm.seed, setActiveRoomId, withAction]
  );

  const onJoinRoom = useCallback(
    async (event: FormEvent<HTMLFormElement>) => {
      event.preventDefault();
      if (!activeRoomId) {
        setErrorMessage('先にルームIDを指定してください');
        return;
      }
      if (!participantForm.id.trim()) {
        setErrorMessage('参加者IDを入力してください');
        return;
      }
      const payload: JoinRoomPayload = {
        id: participantForm.id.trim(),
        name: participantForm.name.trim(),
        team: participantForm.team,
        role: participantForm.role
      };

      await withAction(
        'ルーム参加',
        () => joinRoom(activeRoomId, payload, apiBaseUrl),
        (response) => {
          setRoomState(response.state);
          setLastUpdated(Date.now());
        },
        '参加情報を更新しました'
      );
    },
    [activeRoomId, apiBaseUrl, participantForm, withAction]
  );

  const onSubmitHint = useCallback(
    async (event: FormEvent<HTMLFormElement>) => {
      event.preventDefault();
      if (!activeRoomId || !participantForm.id) {
        return;
      }
      const payload: SubmitHintPayload = {
        actorId: participantForm.id,
        word: hintForm.word.trim(),
        count: hintForm.count
      };

      if (!payload.word) {
        setErrorMessage('ヒントを入力してください');
        return;
      }

      await withAction(
        'ヒント送信',
        () => submitHint(activeRoomId, payload, apiBaseUrl),
        (response) => {
          setRoomState(response.state);
          setLastUpdated(Date.now());
          setHintForm(defaultHint);
        },
        'ヒントを送信しました'
      );
    },
    [activeRoomId, apiBaseUrl, hintForm.count, hintForm.word, participantForm.id, withAction]
  );

  const onGuess = useCallback(
    async (word: string) => {
      if (!activeRoomId || !participantForm.id) {
        return;
      }
      const payload: SubmitGuessPayload = {
        actorId: participantForm.id,
        word
      };

      await withAction(
        '推理',
        () => submitGuess(activeRoomId, payload, apiBaseUrl),
        (response) => {
          setRoomState(response.state);
          setLastUpdated(Date.now());
          if (response.outcome.turnEnded) {
            showStatus('ターンが終了しました');
          }
        },
        '推理を送信しました'
      );
    },
    [activeRoomId, apiBaseUrl, participantForm.id, withAction]
  );

  const onEndTurn = useCallback(async () => {
    if (!activeRoomId || !participantForm.id) {
      return;
    }

    const payload: EndTurnPayload = {
      actorId: participantForm.id
    };

    await withAction(
      'ターン終了',
      () => endTurn(activeRoomId, payload, apiBaseUrl),
      (response) => {
        setRoomState(response.state);
        setLastUpdated(Date.now());
      },
      'ターンを終了しました'
    );
  }, [activeRoomId, apiBaseUrl, participantForm.id, withAction]);

  const generateParticipantId = useCallback(() => {
    const randomId =
      typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function'
        ? crypto.randomUUID().split('-')[0]
        : Math.random().toString(36).slice(2, 8);
    const newId = randomId.toUpperCase();
    setParticipantForm({ ...participantForm, id: newId });
  }, [participantForm, setParticipantForm]);

  const phaseDescription = roomState
    ? `${phaseText[roomState.phase]} — 現在の手番: ${teamText[roomState.currentTurn]}`
    : 'ルーム未接続';

  const lastUpdatedText = lastUpdated ? new Date(lastUpdated).toLocaleTimeString() : '-';

  return (
    <main className="page">
      <section className="sidebar">
        <div className="panel">
          <h2>接続設定</h2>
          <label htmlFor="api-base">APIベースURL</label>
          <input
            id="api-base"
            value={apiBaseUrl}
            onChange={(event) => setApiBaseUrl(event.target.value)}
            placeholder="https://example.com"
          />
        </div>

        <div className="panel">
          <h2>ルーム操作</h2>
          <form className="form" onSubmit={onCreateRoom}>
            <label htmlFor="room-id">ルームID（任意）</label>
            <input
              id="room-id"
              value={createRoomForm.roomId}
              onChange={(event) =>
                setCreateRoomForm((prev) => ({ ...prev, roomId: event.target.value }))
              }
              placeholder="自動生成されます"
            />
            <label htmlFor="seed">シード（任意）</label>
            <input
              id="seed"
              value={createRoomForm.seed}
              onChange={(event) => setCreateRoomForm((prev) => ({ ...prev, seed: event.target.value }))}
              placeholder="乱数シード"
            />
            <button type="submit" disabled={busyAction !== null}>
              {busyAction === 'ルーム作成' ? '作成中…' : 'ルームを作成'}
            </button>
          </form>

          <div className="room-selector">
            <label htmlFor="active-room">ルームID</label>
            <input
              id="active-room"
              value={activeRoomId}
              onChange={(event) => setActiveRoomId(event.target.value)}
              placeholder="ROOM123"
            />
            <button type="button" onClick={() => void fetchRoom(activeRoomId)} disabled={!activeRoomId}>
              再読み込み
            </button>
          </div>
        </div>

        <div className="panel">
          <h2>参加設定</h2>
          <form className="form" onSubmit={onJoinRoom}>
            <label htmlFor="participant-id">参加者ID</label>
            <div className="input-with-action">
              <input
                id="participant-id"
                value={participantForm.id}
                onChange={(event) =>
                  setParticipantForm({ ...participantForm, id: event.target.value })
                }
                placeholder="your-id"
              />
              <button type="button" onClick={generateParticipantId}>
                生成
              </button>
            </div>

            <label htmlFor="participant-name">表示名</label>
            <input
              id="participant-name"
              value={participantForm.name}
              onChange={(event) =>
                setParticipantForm({ ...participantForm, name: event.target.value })
              }
              placeholder="Codemaster"
            />

            <div className="field-row">
              <label htmlFor="participant-team">チーム</label>
              <select
                id="participant-team"
                value={participantForm.team}
                onChange={(event) =>
                  setParticipantForm({ ...participantForm, team: event.target.value as Team })
                }
              >
                <option value="red">赤チーム</option>
                <option value="blue">青チーム</option>
              </select>
            </div>

            <div className="field-row">
              <label htmlFor="participant-role">役割</label>
              <select
                id="participant-role"
                value={participantForm.role}
                onChange={(event) =>
                  setParticipantForm({
                    ...participantForm,
                    role: event.target.value as ParticipantRole
                  })
                }
              >
                <option value="spymaster">スパイマスター</option>
                <option value="operator">オペレーター</option>
              </select>
            </div>

            <button type="submit" disabled={busyAction !== null}>
              {busyAction === 'ルーム参加' ? '参加中…' : '参加 / 更新'}
            </button>
          </form>
        </div>

        <div className="panel info-panel">
          <h3>現在の状態</h3>
          <dl>
            <div>
              <dt>フェーズ</dt>
              <dd>{roomState ? phaseText[roomState.phase] : '-'}</dd>
            </div>
            <div>
              <dt>手番</dt>
              <dd>{roomState ? teamText[roomState.currentTurn] : '-'}</dd>
            </div>
            <div>
              <dt>赤チーム残り</dt>
              <dd>{roomState ? roomState.redRemaining : '-'}</dd>
            </div>
            <div>
              <dt>青チーム残り</dt>
              <dd>{roomState ? roomState.blueRemaining : '-'}</dd>
            </div>
            <div>
              <dt>最終更新</dt>
              <dd>{lastUpdatedText}</dd>
            </div>
          </dl>
          <p className="polling-status">
            {isPolling ? '同期中…' : activeRoomId ? '自動更新中 (2.5秒)' : '未接続'}
          </p>
        </div>
      </section>

      <section className="main">
        <header className="board-header">
          <div>
            <h1>Codenames コントロールパネル</h1>
            <p>{phaseDescription}</p>
          </div>
          {winnerText ? <div className="winner">{winnerText}</div> : null}
        </header>

        {errorMessage ? <div className="alert error">{errorMessage}</div> : null}
        {statusMessage ? <div className="alert success">{statusMessage}</div> : null}

        <div className="board-wrapper">
          <GameBoard
            state={roomState}
            showSpymasterView={participantForm.role === 'spymaster'}
            disabled={!canGuess}
            onGuess={onGuess}
          />
        </div>

        <section className="actions">
          <div className="hint-panel">
            <h3>ヒント</h3>
            <form onSubmit={onSubmitHint}>
              <input
                value={hintForm.word}
                onChange={(event) => setHintForm((prev) => ({ ...prev, word: event.target.value }))}
                placeholder="単語"
                disabled={!canSubmitHint}
              />
              <input
                type="number"
                min={0}
                value={hintForm.count}
                onChange={(event) =>
                  setHintForm((prev) => ({ ...prev, count: Number(event.target.value) }))
                }
                disabled={!canSubmitHint}
              />
              <button type="submit" disabled={!canSubmitHint || busyAction !== null}>
                {busyAction === 'ヒント送信' ? '送信中…' : 'ヒントを送信'}
              </button>
            </form>
            {roomState?.hint ? (
              <div className="hint-info">
                <span>
                  現在のヒント: <strong>{roomState.hint.word}</strong>
                </span>
                <span>残り推理数: {roomState.hint.remainingGuesses}</span>
              </div>
            ) : (
              <p className="hint-placeholder">アクティブなヒントはありません</p>
            )}
          </div>

          <div className="turn-controls">
            <h3>ターン操作</h3>
            <button type="button" onClick={onEndTurn} disabled={!canEndTurn || busyAction !== null}>
              {busyAction === 'ターン終了' ? '送信中…' : 'ターンを終了'}
            </button>
          </div>
        </section>

        <section className="participants">
          <h3>参加者</h3>
          <ParticipantsPanel state={roomState} selfId={participantForm.id} />
        </section>
      </section>
    </main>
  );
}

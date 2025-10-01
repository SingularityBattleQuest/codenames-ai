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

  const panelClass =
    'rounded-3xl border border-slate-400/40 bg-surface p-5 shadow-2xl shadow-black/30 backdrop-blur';
  const sectionHeadingClass =
    'mb-4 text-[0.7rem] font-semibold uppercase tracking-[0.14em] text-slate-200/80';
  const inputClass =
    'w-full rounded-xl border border-slate-500/40 bg-slate-900/70 px-3 py-2 text-sm text-slate-100 placeholder:text-slate-400 focus:border-sky-500 focus:outline-none focus:ring-2 focus:ring-sky-500/30';
  const buttonClass =
    'inline-flex items-center justify-center rounded-xl bg-gradient-to-r from-sky-500 to-violet-500 px-4 py-2 text-[0.7rem] font-semibold uppercase tracking-[0.14em] text-white transition hover:opacity-90 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-sky-400 disabled:cursor-not-allowed disabled:opacity-60';
  const subtleButtonClass =
    'inline-flex items-center justify-center rounded-xl border border-slate-500/40 bg-slate-900/60 px-3 py-2 text-[0.7rem] font-semibold uppercase tracking-[0.14em] text-slate-200 transition hover:border-sky-400/60 hover:text-white focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-sky-400 disabled:cursor-not-allowed disabled:opacity-60';
  const labelClass = 'block text-[0.7rem] uppercase tracking-[0.14em] text-slate-300/80';
  const alertBaseClass = 'rounded-2xl border px-4 py-3 text-sm';

  return (
    <main className="mx-auto flex w-full max-w-7xl flex-col gap-8 px-6 py-8 lg:flex-row lg:gap-10 lg:px-10 xl:px-12">
      <section className="flex w-full flex-col gap-6 lg:w-80 xl:w-96">
        <div className={panelClass}>
          <h2 className={sectionHeadingClass}>接続設定</h2>
          <label className={labelClass} htmlFor="api-base">
            APIベースURL
          </label>
          <input
            className={inputClass}
            id="api-base"
            value={apiBaseUrl}
            onChange={(event) => setApiBaseUrl(event.target.value)}
            placeholder="https://example.com"
          />
        </div>

        <div className={panelClass}>
          <h2 className={sectionHeadingClass}>ルーム操作</h2>
          <form className="grid gap-3" onSubmit={onCreateRoom}>
            <label className={labelClass} htmlFor="room-id">
              ルームID（任意）
            </label>
            <input
              className={inputClass}
              id="room-id"
              value={createRoomForm.roomId}
              onChange={(event) =>
                setCreateRoomForm((prev) => ({ ...prev, roomId: event.target.value }))
              }
              placeholder="自動生成されます"
            />
            <label className={labelClass} htmlFor="seed">
              シード（任意）
            </label>
            <input
              className={inputClass}
              id="seed"
              value={createRoomForm.seed}
              onChange={(event) => setCreateRoomForm((prev) => ({ ...prev, seed: event.target.value }))}
              placeholder="乱数シード"
            />
            <button className={buttonClass} type="submit" disabled={busyAction !== null}>
              {busyAction === 'ルーム作成' ? '作成中…' : 'ルームを作成'}
            </button>
          </form>

          <div className="mt-6 space-y-3">
            <label className={labelClass} htmlFor="active-room">
              ルームID
            </label>
            <input
              className={inputClass}
              id="active-room"
              value={activeRoomId}
              onChange={(event) => setActiveRoomId(event.target.value)}
              placeholder="ROOM123"
            />
            <button
              className={subtleButtonClass}
              type="button"
              onClick={() => void fetchRoom(activeRoomId)}
              disabled={!activeRoomId}
            >
              再読み込み
            </button>
          </div>
        </div>

        <div className={panelClass}>
          <h2 className={sectionHeadingClass}>参加設定</h2>
          <form className="grid gap-3" onSubmit={onJoinRoom}>
            <label className={labelClass} htmlFor="participant-id">
              参加者ID
            </label>
            <div className="grid grid-cols-[minmax(0,1fr)_auto] gap-2">
              <input
                className={inputClass}
                id="participant-id"
                value={participantForm.id}
                onChange={(event) =>
                  setParticipantForm({ ...participantForm, id: event.target.value })
                }
                placeholder="your-id"
              />
              <button className={subtleButtonClass} type="button" onClick={generateParticipantId}>
                生成
              </button>
            </div>

            <label className={labelClass} htmlFor="participant-name">
              表示名
            </label>
            <input
              className={inputClass}
              id="participant-name"
              value={participantForm.name}
              onChange={(event) =>
                setParticipantForm({ ...participantForm, name: event.target.value })
              }
              placeholder="Codemaster"
            />

            <label className={labelClass} htmlFor="participant-team">
              チーム
            </label>
            <select
              className={inputClass}
              id="participant-team"
              value={participantForm.team}
              onChange={(event) =>
                setParticipantForm({ ...participantForm, team: event.target.value as Team })
              }
            >
              <option value="red">赤チーム</option>
              <option value="blue">青チーム</option>
            </select>

            <label className={labelClass} htmlFor="participant-role">
              役割
            </label>
            <select
              className={inputClass}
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

            <button className={buttonClass} type="submit" disabled={busyAction !== null}>
              {busyAction === 'ルーム参加' ? '参加中…' : '参加 / 更新'}
            </button>
          </form>
        </div>

        <div className={panelClass}>
          <h3 className="mb-4 text-[0.75rem] uppercase tracking-[0.16em] text-slate-200/80">
            現在の状態
          </h3>
          <dl className="grid grid-cols-2 gap-x-4 gap-y-3 text-sm">
            <div>
              <dt className="text-[0.7rem] uppercase tracking-[0.14em] text-slate-400/80">フェーズ</dt>
              <dd className="font-semibold text-slate-100">
                {roomState ? phaseText[roomState.phase] : '-'}
              </dd>
            </div>
            <div>
              <dt className="text-[0.7rem] uppercase tracking-[0.14em] text-slate-400/80">手番</dt>
              <dd className="font-semibold text-slate-100">
                {roomState ? teamText[roomState.currentTurn] : '-'}
              </dd>
            </div>
            <div>
              <dt className="text-[0.7rem] uppercase tracking-[0.14em] text-slate-400/80">赤チーム残り</dt>
              <dd className="font-semibold text-rose-200">
                {roomState ? roomState.redRemaining : '-'}
              </dd>
            </div>
            <div>
              <dt className="text-[0.7rem] uppercase tracking-[0.14em] text-slate-400/80">青チーム残り</dt>
              <dd className="font-semibold text-sky-200">
                {roomState ? roomState.blueRemaining : '-'}
              </dd>
            </div>
            <div>
              <dt className="text-[0.7rem] uppercase tracking-[0.14em] text-slate-400/80">最終更新</dt>
              <dd className="font-semibold text-slate-100">{lastUpdatedText}</dd>
            </div>
          </dl>
          <p className="mt-4 text-[0.7rem] uppercase tracking-[0.16em] text-slate-300/70">
            {isPolling ? '同期中…' : activeRoomId ? '自動更新中 (2.5秒)' : '未接続'}
          </p>
        </div>
      </section>

      <section className="flex min-w-0 flex-1 flex-col gap-6">
        <header className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
          <div className="space-y-1">
            <h1 className="text-2xl font-bold tracking-wide text-white">Codenames コントロールパネル</h1>
            <p className="text-sm text-slate-200/80">{phaseDescription}</p>
          </div>
          {winnerText ? (
            <div className="inline-flex items-center rounded-full border border-amber-300/50 bg-amber-400/20 px-4 py-1 text-sm font-semibold uppercase tracking-[0.12em] text-amber-100">
              {winnerText}
            </div>
          ) : null}
        </header>

        {errorMessage ? (
          <div className={`${alertBaseClass} border-rose-400/40 bg-rose-500/15 text-rose-100`}>
            {errorMessage}
          </div>
        ) : null}
        {statusMessage ? (
          <div className={`${alertBaseClass} border-emerald-400/40 bg-emerald-500/15 text-emerald-100`}>
            {statusMessage}
          </div>
        ) : null}

        <div className="rounded-3xl border border-slate-400/35 bg-surface p-6 shadow-inner shadow-white/5">
          <GameBoard
            state={roomState}
            showSpymasterView={participantForm.role === 'spymaster'}
            disabled={!canGuess}
            onGuess={onGuess}
          />
        </div>

        <section className="grid gap-5 md:grid-cols-2">
          <div className="rounded-2xl border border-slate-400/35 bg-surface p-5 shadow-lg shadow-black/25 backdrop-blur">
            <h3 className="mb-4 text-[0.75rem] uppercase tracking-[0.16em] text-slate-200/80">ヒント</h3>
            <form
              className="grid gap-3 sm:grid-cols-[minmax(0,1fr)_100px_auto] sm:items-center"
              onSubmit={onSubmitHint}
            >
              <input
                className={inputClass}
                value={hintForm.word}
                onChange={(event) => setHintForm((prev) => ({ ...prev, word: event.target.value }))}
                placeholder="単語"
                disabled={!canSubmitHint}
              />
              <input
                className={inputClass}
                type="number"
                min={0}
                value={hintForm.count}
                onChange={(event) =>
                  setHintForm((prev) => ({ ...prev, count: Number(event.target.value) }))
                }
                disabled={!canSubmitHint}
              />
              <button className={buttonClass} type="submit" disabled={!canSubmitHint || busyAction !== null}>
                {busyAction === 'ヒント送信' ? '送信中…' : 'ヒントを送信'}
              </button>
            </form>
            {roomState?.hint ? (
              <div className="mt-4 flex flex-wrap gap-3 text-sm text-slate-200/80">
                <span>
                  現在のヒント: <strong className="text-white">{roomState.hint.word}</strong>
                </span>
                <span>残り推理数: {roomState.hint.remainingGuesses}</span>
              </div>
            ) : (
              <p className="mt-4 text-sm text-slate-300/70">アクティブなヒントはありません</p>
            )}
          </div>

          <div className="rounded-2xl border border-slate-400/35 bg-surface p-5 shadow-lg shadow-black/25 backdrop-blur">
            <h3 className="mb-4 text-[0.75rem] uppercase tracking-[0.16em] text-slate-200/80">ターン操作</h3>
            <button
              className={buttonClass}
              type="button"
              onClick={onEndTurn}
              disabled={!canEndTurn || busyAction !== null}
            >
              {busyAction === 'ターン終了' ? '送信中…' : 'ターンを終了'}
            </button>
          </div>
        </section>

        <section className="rounded-3xl border border-slate-400/35 bg-surface p-6 shadow-xl shadow-black/30 backdrop-blur">
          <h3 className="mb-4 text-[0.75rem] uppercase tracking-[0.16em] text-slate-200/80">参加者</h3>
          <ParticipantsPanel state={roomState} selfId={participantForm.id} />
        </section>
      </section>
    </main>
  );
}

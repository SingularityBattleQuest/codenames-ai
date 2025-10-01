'use client';

import type { GameState, Participant } from '@/lib/types';

interface ParticipantsPanelProps {
  state: GameState | null;
  selfId: string;
}

const labelMap = {
  spymaster: 'SPYMASTER',
  operator: 'OPERATOR'
} as const;

const teamLabel = {
  red: 'RED TEAM',
  blue: 'BLUE TEAM'
} as const;

function sortParticipants(participants: Participant[]): Participant[] {
  return [...participants].sort((a, b) => a.joinedAt.localeCompare(b.joinedAt));
}

export function ParticipantsPanel({ state, selfId }: ParticipantsPanelProps) {
  if (!state) {
    return null;
  }

  const participants = Object.values(state.participants);
  const red = sortParticipants(participants.filter((p) => p.team === 'red'));
  const blue = sortParticipants(participants.filter((p) => p.team === 'blue'));

  const renderParticipant = (participant: Participant) => {
    const isSelf = participant.id === selfId;
    return (
      <li
        key={participant.id}
        className="flex items-center justify-between rounded-xl border border-slate-400/30 bg-white/5 px-3 py-2 text-sm shadow-sm"
      >
        <div className="flex items-center gap-2">
          <span className="font-semibold tracking-wide">
            {participant.name || '(no name)'}
          </span>
          {isSelf ? (
            <span className="rounded-full border border-emerald-300/40 bg-emerald-400/15 px-2 py-0.5 text-[0.65rem] font-semibold tracking-[0.12em] text-emerald-100">
              YOU
            </span>
          ) : null}
        </div>
        <span className="text-[0.7rem] uppercase tracking-[0.1em] text-slate-200/80">
          {labelMap[participant.role]}
        </span>
      </li>
    );
  };

  const teamBlockClass =
    'rounded-2xl border border-slate-400/35 bg-surface p-4 shadow-lg shadow-black/20 backdrop-blur';

  return (
    <div className="grid gap-4">
      <div className={`${teamBlockClass} ring-1 ring-rose-400/20`}>
        <header className="mb-3 flex items-center justify-between text-[0.7rem] uppercase tracking-[0.12em] text-slate-200/80">
          <span>{teamLabel.red}</span>
          <span className="rounded-full border border-slate-400/40 bg-slate-900/60 px-2 py-0.5 text-[0.65rem] font-semibold">
            {red.length}
          </span>
        </header>
        <ul className="grid gap-2">{red.map(renderParticipant)}</ul>
      </div>
      <div className={`${teamBlockClass} ring-1 ring-sky-400/20`}>
        <header className="mb-3 flex items-center justify-between text-[0.7rem] uppercase tracking-[0.12em] text-slate-200/80">
          <span>{teamLabel.blue}</span>
          <span className="rounded-full border border-slate-400/40 bg-slate-900/60 px-2 py-0.5 text-[0.65rem] font-semibold">
            {blue.length}
          </span>
        </header>
        <ul className="grid gap-2">{blue.map(renderParticipant)}</ul>
      </div>
    </div>
  );
}

export default ParticipantsPanel;

'use client';

import type { GameState, Participant } from '@/lib/types';
import styles from './ParticipantsPanel.module.css';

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
      <li key={participant.id} className={styles.participant}>
        <div>
          <span className={styles.name}>{participant.name || '(no name)'}</span>
          {isSelf ? <span className={styles.self}>YOU</span> : null}
        </div>
        <span className={styles.role}>{labelMap[participant.role]}</span>
      </li>
    );
  };

  return (
    <div className={styles.wrapper}>
      <div className={styles.teamBlock} data-team="red">
        <header>
          <span className={styles.teamLabel}>{teamLabel.red}</span>
          <span className={styles.count}>{red.length}</span>
        </header>
        <ul>{red.map(renderParticipant)}</ul>
      </div>
      <div className={styles.teamBlock} data-team="blue">
        <header>
          <span className={styles.teamLabel}>{teamLabel.blue}</span>
          <span className={styles.count}>{blue.length}</span>
        </header>
        <ul>{blue.map(renderParticipant)}</ul>
      </div>
    </div>
  );
}

export default ParticipantsPanel;

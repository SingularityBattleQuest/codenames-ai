'use client';

import type { Card, CardAffiliation, GameState } from '@/lib/types';
import styles from './GameBoard.module.css';

const affiliationColors: Record<CardAffiliation, string> = {
  red_agent: '#b91c1c',
  blue_agent: '#1d4ed8',
  bystander: '#facc15',
  assassin: '#111827'
};

const hiddenColors: Record<CardAffiliation, string> = {
  red_agent: 'rgba(185, 28, 28, 0.2)',
  blue_agent: 'rgba(29, 78, 216, 0.2)',
  bystander: 'rgba(250, 204, 21, 0.2)',
  assassin: 'rgba(17, 24, 39, 0.2)'
};

interface GameBoardProps {
  state: GameState | null;
  showSpymasterView: boolean;
  disabled: boolean;
  onGuess: (word: string) => void;
}

function cardBackground(card: Card, showSpymasterView: boolean) {
  if (card.revealed) {
    return affiliationColors[card.affiliation];
  }
  if (showSpymasterView) {
    return hiddenColors[card.affiliation];
  }
  return 'rgba(248, 250, 252, 0.1)';
}

function cardLabel(card: Card, showSpymasterView: boolean) {
  if (card.revealed || showSpymasterView) {
    switch (card.affiliation) {
      case 'red_agent':
        return 'RED';
      case 'blue_agent':
        return 'BLUE';
      case 'bystander':
        return 'BYSTANDER';
      case 'assassin':
        return 'ASSASSIN';
      default:
        return '';
    }
  }
  return '';
}

function isCardDisabled(card: Card, disabled: boolean) {
  if (disabled) {
    return true;
  }
  if (card.revealed) {
    return true;
  }
  return false;
}

const getTextColor = (card: Card) => {
  if (!card.revealed) {
    return '#f8fafc';
  }
  if (card.affiliation === 'bystander') {
    return '#1f2937';
  }
  if (card.affiliation === 'assassin') {
    return '#f8fafc';
  }
  return '#f8fafc';
};

export function GameBoard({ state, showSpymasterView, disabled, onGuess }: GameBoardProps) {
  if (!state) {
    return (
      <div className={styles.placeholder}>
        <p>ルームを選択するとボードが表示されます。</p>
      </div>
    );
  }

  const handleClick = (card: Card) => {
    if (!isCardDisabled(card, disabled)) {
      onGuess(card.word);
    }
  };

  return (
    <div className={styles.board}>
      {state.board.map((card) => {
        const label = cardLabel(card, showSpymasterView);
        const disabledCard = isCardDisabled(card, disabled);
        const background = cardBackground(card, showSpymasterView);
        const textColor = getTextColor(card);

        return (
          <button
            key={card.word}
            type="button"
            className={`${styles.card} ${disabledCard ? styles.disabled : ''} ${card.revealed ? styles.revealed : ''}`}
            onClick={() => handleClick(card)}
            style={{
              background,
              color: textColor,
              borderColor: card.revealed ? background : 'rgba(148, 163, 184, 0.3)'
            }}
            disabled={disabledCard}
          >
            <span className={styles.word}>{card.word}</span>
            {label ? <span className={styles.badge}>{label}</span> : null}
          </button>
        );
      })}
    </div>
  );
}

export default GameBoard;

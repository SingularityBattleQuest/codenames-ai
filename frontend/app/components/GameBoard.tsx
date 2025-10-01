'use client';

import type { Card, CardAffiliation, GameState } from '@/lib/types';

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
      <div className="grid min-h-[320px] place-items-center rounded-2xl border border-dashed border-slate-400/40 text-sm text-slate-200/70">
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
    <div className="grid w-full grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-5">
      {state.board.map((card) => {
        const label = cardLabel(card, showSpymasterView);
        const disabledCard = isCardDisabled(card, disabled);
        const background = cardBackground(card, showSpymasterView);
        const textColor = getTextColor(card);

        const baseClass =
          'relative rounded-2xl border border-slate-400/40 px-3 py-5 text-sm font-semibold uppercase tracking-[0.06em] shadow-[0_14px_35px_rgba(15,23,42,0.55)] transition duration-150 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-sky-400';
        const revealedClass = card.revealed ? ' ring-1 ring-white/20' : '';
        const interactiveClass = disabledCard
          ? ' cursor-not-allowed opacity-70'
          : ' hover:-translate-y-1 hover:shadow-[0_18px_40px_rgba(15,23,42,0.65)]';

        return (
          <button
            key={card.word}
            type="button"
            className={`${baseClass}${revealedClass}${interactiveClass}`}
            onClick={() => handleClick(card)}
            style={{
              background,
              color: textColor,
              borderColor: card.revealed ? background : 'rgba(148, 163, 184, 0.3)'
            }}
            disabled={disabledCard}
          >
            <span className="block text-base font-bold tracking-[0.08em] text-slate-50 drop-shadow-sm">
              {card.word}
            </span>
            {label ? (
              <span className="absolute bottom-2 right-3 text-[0.65rem] font-semibold tracking-[0.12em] text-white/80">
                {label}
              </span>
            ) : null}
          </button>
        );
      })}
    </div>
  );
}

export default GameBoard;

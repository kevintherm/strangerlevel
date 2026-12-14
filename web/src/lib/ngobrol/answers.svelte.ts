/** Revealed Ngobrol answers indexed by their negative server ref (-1, -2, …), so replies can quote them locally. */
export type AnswerQuote = { kind: 'answer'; from: 'me' | 'them'; text: string };

class Answers {
  #by = $state<Record<number, AnswerQuote>>({});

  set(ref: number | undefined, from: 'me' | 'them', text: string | undefined) {
    if (!ref || ref >= 0 || !text) return;
    const prev = this.#by[ref];
    if (prev && prev.from === from && prev.text === text) return;
    this.#by[ref] = { kind: 'answer', from, text };
  }

  get(ref: number): AnswerQuote | undefined {
    return this.#by[ref];
  }

  clear() {
    this.#by = {};
  }
}

export const answers = new Answers();

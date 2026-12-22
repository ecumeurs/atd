import React, { useState } from 'react';
import type { FC } from 'react';

type Props<T> = { items: T[]; render: (t: T) => React.ReactNode };

// @link-spec [[rule_a]] want: List
export function List<T extends { id: string }>({ items, render }: Props<T>) {
  const [open, setOpen] = useState<boolean>(false);
  const small = items.length < 3 && open;
  return (
    <>
      {/* @link-spec [[rule_a]] want: List */}
      <ul onClick={() => setOpen((o) => !o)} data-x="a > b" title='it"s'>
        {items.map((it) => (
          <li key={it.id} className={small ? 'a' : "b"}>
            {render(it)} &lt; don't {"}"} {`${it.id}}`}
          </li>
        ))}
      </ul>
      {open && <Modal<T> onClose={() => setOpen(false)} />}
      <p>1 < 2 is not valid but {'<'} is</p>
    </>
  );
}

// @link-spec [[rule_a]] want: Card
export const Card: FC<{ title: string }> = ({ title, children }) => (
  <section>
    <h1>{title}</h1>
    {children}
  </section>
);

// @link-spec [[rule_a]] want: identity
export const identity = <T,>(x: T): T => x;

// @link-spec [[rule_a]] want: pick
const pick = <T extends object, K extends keyof T>(o: T, k: K) => o[k];

// @link-spec [[rule_a]] want: class Legacy
export class Legacy extends React.Component<Props<string>, { n: number }> {
  state = { n: 0 };

  // @link-spec [[rule_a]] want: Legacy.componentDidMount
  componentDidMount() { this.setState({ n: 1 }); }

  // @link-spec [[rule_a]] want: Legacy.render
  render() {
    const { n } = this.state;
    return n > 0 ? <b>{n}</b> : <i />;
  }
}

// @link-spec [[rule_a]] want: compare
export function compare(a: number, b: number) { return a < b ? -1 : a > b ? 1 : 0; }

// @link-spec [[rule_a]] want: default export
export default React.memo(List);

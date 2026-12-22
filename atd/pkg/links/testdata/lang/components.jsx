import React from 'react';

// @link-spec [[rule_a]] want: Comp
export function Comp({ items }) {
  // @link-spec [[rule_a]] want: Comp
  const x = items.map((i) => <li key={i.id}>{i.name} it's {`a}`}</li>);
  return (
    <ul className="a">
      {/* @link-spec [[rule_a]] want: Comp */}
      {x} don't break "this
    </ul>
  );
}

// @link-spec [[rule_a]] want: Memo
export const Memo = React.memo(function Inner(props) {
  return <div>{props.a > 1 ? <b>1</b> : null}</div>;
});

// @link-spec [[rule_a]] want: useThing
export const useThing = () => {
  const [s, set] = useState(0);
  return s;
};

// @link-spec [[rule_a]] want: legacy
module.exports.legacy = function (a) { return a; };

// @link-spec [[rule_a]] want: Thing.method
Thing.prototype.method = function () {};

// @link-spec [[rule_a]] want: K
const K = class extends Base { m() {} };

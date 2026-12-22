import { x } from './x';

// @link-spec [[rule_a]] want: plain
export function plain(a: number): number { return a; }

// @link-spec [[rule_a]] want: asyncGen
export async function* asyncGen<T extends { a: string }>(x: T): AsyncGenerator<T> { yield x; }

// @link-spec [[rule_a]] want: arrow
export const arrow = async (a: number, b = { c: 1 }): Promise<void> => {
  await x(a);
};

// @link-spec [[rule_a]] want: multi
export function multi(
  a: string,
  opts: { b: number; c?: () => void } = {},
): Record<string, { d: number }> {
  return {};
}

// @link-spec [[rule_a]] want: over
export function over(a: string): string;
export function over(a: number): number;
export function over(a: any): any { return a; }

// @link-spec [[rule_a]] want: interface Foo
export interface Foo<T = unknown> extends Bar {
  // @link-spec [[rule_a]] want: Foo.method
  method(a: T): void;
  prop: string;
}

// @link-spec [[rule_a]] want: type Union
export type Union =
  | { kind: 'a'; v: number }
  | { kind: 'b' };

// @link-spec [[rule_a]] want: enum Color
export enum Color { Red = 'r', Green = 'g' }

// @link-spec [[rule_a]] want: class Base
@Injectable()
export abstract class Base<T> extends Parent implements I, J {
  // @link-spec [[rule_a]] want: Base.field
  private readonly field = new Map<string, T>();

  // @link-spec [[rule_a]] want: Base.constructor
  constructor(private readonly dep: Dep, @Inject(TOKEN) other: Other) { super(); }

  // @link-spec [[rule_a]] want: Base.value
  get value(): T { return this.v; }

  // @link-spec [[rule_a]] want: Base.staticAsync
  @Decorator({ a: 1 })
  static async staticAsync<U>(u: U): Promise<U> { return u; }

  // @link-spec [[rule_a]] want: Base.handler
  handler = (e: Event): void => {
    if (e) { this.x(); }
  };

  // @link-spec [[rule_a]] want: Base.abstractM
  protected abstract abstractM(): void;

  // @link-spec [[rule_a]] want: Base.#priv
  #priv(): void {}
}

// @link-spec [[rule_a]] want: namespace NS
export namespace NS {
  // @link-spec [[rule_a]] want: NS.inner
  export function inner() {}
}

// @link-spec [[rule_a]] want: default export
export default function () { return 1; }

// @link-spec [[rule_a]] want: api
export const api = {
  // @link-spec [[rule_a]] want: api.get
  get(id: string) { return fetch(`/x/${id}`); },
  // @link-spec [[rule_a]] want: api.post
  post: async (b: Body) => { return 1; },
};

const re = /[{}"']/g; const t = `a ${ { b: `}` }.b } c`;

// @link-spec [[rule_a]] want: afterRegex
function afterRegex() { return a / b / c; }

// @link-spec [[rule_a]] want: block
router.get('/x', async (req, res) => { res.send(1); });

// @link-spec [[rule_a]] want: block
declare module 'foo' { export const z: number; }

// @link-spec [[rule_a]] want: gen
const gen = <T,>(a: T) => a;

// @link-spec [[rule_a]] want: { a1, b1 }
export const { a1, b1 } = make();

// @link-spec [[rule_a]] want: counter
let counter = 0;

// @link-spec [[rule_a]] want: cfg
export const cfg = { a: 1 } satisfies Cfg;

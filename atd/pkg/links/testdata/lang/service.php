<?php
declare(strict_types=1);

namespace App\Service;

use App\Repo\{UserRepo, OrderRepo};

// @link-spec [[rule_a]] want: TOP
const TOP = 3;

# @link-spec [[rule_a]] want: helper
function helper(array $a, ?string $b = null): ?int { return null; }

/**
 * Doc.
 * @link-spec [[rule_a]] want: class OrderService
 */
#[AsService(tag: 'x')]
final class OrderService extends Base implements A, B
{
    use Loggable, Countable { Loggable::log as protected; }

    // @link-spec [[rule_a]] want: OrderService::MAX
    public const MAX = 10;

    // @link-spec [[rule_a]] want: OrderService::$repo
    private static ?UserRepo $repo = null;

    // @link-spec [[rule_a]] want: OrderService::__construct
    public function __construct(
        private readonly OrderRepo $orders,
        protected int $n = 5,
    ) {
    }

    /** @link-spec [[rule_a]] want: OrderService::place */
    #[Route('/order/{id}', methods: ['POST'])]
    public function place(int $id): array
    {
        $s = "braces { in \"string\" $id {$this->n} }";
        $h = <<<EOT
        heredoc with { and ' and " and // not comment
        EOT;
        $n = <<<'NOW'
        nowdoc } } }
        NOW;
        // @link-spec [[rule_a]] want: OrderService::place
        $f = function ($x) use ($id) { return $x + $id; };
        $g = fn($x) => $x * 2;
        return match (true) { $id > 1 => [1], default => [] };
    }

    // @link-spec [[rule_a]] want: OrderService::abs
    abstract protected function abs(): void;

    // @link-spec [[rule_a]] want: OrderService::stat
    public static function stat(): static { return new static(); }
}

// @link-spec [[rule_a]] want: interface Payable
interface Payable { 
    // @link-spec [[rule_a]] want: Payable::pay
    public function pay(float $amt): bool;
}

// @link-spec [[rule_a]] want: trait Loggable
trait Loggable { public function log(string $m): void {} }

// @link-spec [[rule_a]] want: enum Status
enum Status: string {
    case Open = 'open';
    // @link-spec [[rule_a]] want: Status::label
    public function label(): string { return ucfirst($this->value); }
}

// @link-spec [[rule_a]] want: block
Route::get('/users/{id}', [UserController::class, 'show'])->name('users.show');

// @link-spec [[rule_a]] want: LEGACY
define('LEGACY', 1);
?>
<div class="x"><?php echo $a; ?> it's html { here </div>
<?php
// @link-spec [[rule_a]] want: afterHtml
function afterHtml() {}

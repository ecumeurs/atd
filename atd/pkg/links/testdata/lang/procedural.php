<?php
/**
 * Plugin Name: Thing
 */

if (!defined('ABSPATH')) {
    exit;
}

require_once __DIR__ . '/inc/helpers.php';

// @link-spec [[rule_a]] want: block
add_action('init', function () {
    register_post_type('thing', ['public' => true]);
});

// @link-spec [[rule_a]] want: thing_render
function thing_render($atts = [], $content = null)
{
    $a = shortcode_atts(['id' => 0], $atts);
    ob_start(); ?>
    <div class="thing" data-id="<?php echo esc_attr($a['id']); ?>">
        <?php if ($content): ?>
            <p>it's <?= $content ?> { unbalanced in html</p>
        <?php else: ?>
            <!-- @link-spec [[rule_a]] want: thing_render -->
            <p>none</p>
        <?php endif; ?>
    </div>
    <?php
    return ob_get_clean();
}

if (!function_exists('thing_helper')) {
    // @link-spec [[rule_a]] want: thing_helper
    function thing_helper(string $s): string { return "x{$s}y ${s} \" }"; }
}

// @link-spec [[rule_a]] want: class Repo
abstract class Repo implements \Countable, \ArrayAccess
{
    // @link-spec [[rule_a]] want: Repo::TABLE
    protected const string TABLE = 'things';
    public ?int $id = null, $other;
    var $legacy;

    // @link-spec [[rule_a]] want: Repo::find
    public static function find(int|string $id, ?callable $cb = null): ?static
    {
        global $wpdb;
        $sql = <<<SQL
            SELECT * FROM {$wpdb->prefix}things WHERE id = %d -- { not code
            SQL;
        return $cb ? $cb($wpdb->get_row($wpdb->prepare($sql, $id))) : null;
    }

    // @link-spec [[rule_a]] want: Repo::count
    public function count(): int { return 0; } // trailing
    # @link-spec [[rule_a]] want: Repo::offsetGet
    #[\ReturnTypeWillChange]
    public function offsetGet($k) { return $this->{$k} ?? null; }
}

// @link-spec [[rule_a]] want: test: adds numbers
test('adds numbers', function () {
    expect(1 + 1)->toBe(2);
});

// @link-spec [[rule_a]] want: suite: math
describe('math', function () {
    // @link-spec [[rule_a]] want: test: math › subtracts
    it('subtracts', fn () => expect(2 - 1)->toBe(1));
});

// @link-spec [[rule_a]] want: block
return [
    'a' => 1,
];

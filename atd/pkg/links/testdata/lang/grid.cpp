#include "w.hpp"

namespace game::core {

namespace {
// @link-spec [[rule_a]] want: helper
int helper(int a) { return a << 2; }
}

// @link-spec [[rule_a]] want: Grid::resize
template <typename T, std::size_t N>
void Grid<T, N>::resize(int w, int h)
{
    if (w > 0) { w_ = w; }
#ifdef DEBUG
    if (h) {
#else
    if (h > 1) {
#endif
        log("x");
    }
}

// @link-spec [[rule_a]] want: compute
int compute(const Vec& v, int (*cb)(int))
{
    auto f = [&](int x) -> int { return x * 2; };
    const char* s = R"(raw " { string)";
    char c = '{'; char q = '\'';
    return f(1'000);
}

// @link-spec [[rule_a]] want: operator==
bool operator==(const Pos& a, const Pos& b) { return a.x == b.x; }

// @link-spec [[rule_a]] want: Engine::Engine
Engine::Engine(int a)
    : a_(a)
    , b_{a, 2}
{
}

// @link-spec [[rule_a]] want: Engine::~Engine
Engine::~Engine() = default;

// @link-spec [[rule_a]] want: Engine::kMax
const int Engine::kMax = 4;

// @link-spec [[rule_a]] want: kTable
constexpr std::array<int, 3> kTable = {1, 2, 3};

// @link-spec [[rule_a]] want: FILE-WIDE
extern "C" {
// @link-spec [[rule_a]] want: c_api
void c_api(void) {}
}

// @link-spec [[rule_a]] want: main
auto main(int argc, char** argv) -> int { return 0; }

// @link-spec [[rule_a]] want: test: GridTest.Resizes
TEST(GridTest, Resizes) { EXPECT_EQ(1, 1); }

// @link-spec [[rule_a]] want: test: grid resizes
TEST_CASE("grid resizes", "[grid]") { REQUIRE(true); }

} // namespace

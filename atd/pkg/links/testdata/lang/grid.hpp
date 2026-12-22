#pragma once
#include <vector>

// @link-spec [[rule_a]] want: #define MAXN
#define MAXN 10

// @link-spec [[rule_a]] want: #define FOO
#define FOO(x) do { \
    bar(x);         \
} while (0)

namespace game::core {

// @link-spec [[rule_a]] want: enum Kind
enum class Kind : uint8_t { A, B };

// @link-spec [[rule_a]] want: using Vec
using Vec = std::vector<int>;

// @link-spec [[rule_a]] want: struct Pos
struct Pos { int x{0}; int y = 0; };

// @link-spec [[rule_a]] want: class Grid
template <typename T, std::size_t N = 4>
class Grid final : public Base<T>, private Mixin {
public:
    // @link-spec [[rule_a]] want: Grid::Grid
    explicit Grid(int w) : w_(w), data_{} {}

    // @link-spec [[rule_a]] want: Grid::~Grid
    virtual ~Grid() override = default;

    // @link-spec [[rule_a]] want: Grid::at
    [[nodiscard]] const T& at(int i) const noexcept { return data_[i]; }

    // @link-spec [[rule_a]] want: Grid::operator[]
    T& operator[](std::size_t i) { return data_[i]; }

    // @link-spec [[rule_a]] want: Grid::resize
    void resize(int w, int h = 0);

    // @link-spec [[rule_a]] want: Grid::make
    template <class U>
    static Grid<U> make(U&& u);

    // @link-spec [[rule_a]] want: Grid::pure
    virtual void pure() = 0;

private:
    // @link-spec [[rule_a]] want: Grid::w_
    int w_;
    std::array<T, N> data_;
};

// @link-spec [[rule_a]] want: compute
int compute(const Vec& v, int (*cb)(int) = nullptr);

} // namespace game::core

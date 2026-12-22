// Widget header.
#ifndef WIDGET_H
#define WIDGET_H

#include <QObject>

class QTimer;
struct Config;

namespace ui {
namespace detail {

// @link-spec [[rule_a]] want: struct Outer
struct Outer
{
    // @link-spec [[rule_a]] want: struct Outer::Inner
    struct Inner {
        int a;
        // @link-spec [[rule_a]] want: Outer::Inner::run
        void run() const;
    };
    // @link-spec [[rule_a]] want: enum Outer::Mode
    enum Mode { Fast, Slow };
    Inner inner;
};

} // namespace detail

// @link-spec [[rule_a]] want: class Widget
class EXPORT_API Widget : public QObject
{
    Q_OBJECT
    Q_PROPERTY(int count READ count NOTIFY countChanged)

public:
    // @link-spec [[rule_a]] want: Widget::Widget
    explicit Widget(QObject *parent = nullptr);
    ~Widget() override;

    // @link-spec [[rule_a]] want: Widget::count
    int count() const { return m_count; }

    // @link-spec [[rule_a]] want: Widget::create
    static std::unique_ptr<Widget> create(const std::map<std::string, std::vector<int>> &cfg,
                                          std::function<void(int)> cb = {});

signals:
    // @link-spec [[rule_a]] want: Widget::countChanged
    void countChanged(int);

public slots:
    // @link-spec [[rule_a]] want: Widget::reset
    void reset();

protected:
    void timerEvent(QTimerEvent *e) override;

private:
    // @link-spec [[rule_a]] want: Widget::m_count
    int m_count = 0;
    std::function<void(int)> m_cb;
    static constexpr int kLimit{12};
    friend class WidgetTest;
};

// @link-spec [[rule_a]] want: struct Hash
template <>
struct Hash<Widget> {
    // @link-spec [[rule_a]] want: Hash::operator()
    std::size_t operator()(const Widget &w) const noexcept;
};

// @link-spec [[rule_a]] want: is_widget_v
template <typename T>
constexpr bool is_widget_v = std::is_base_of_v<Widget, T>;

// @link-spec [[rule_a]] want: clamp
template <typename T>
    requires std::integral<T>
[[nodiscard]] inline T clamp(T v, T lo, T hi) noexcept(noexcept(v < lo))
{
    return v < lo ? lo : (v > hi ? hi : v);
}

// @link-spec [[rule_a]] want: operator<<
std::ostream &operator<<(std::ostream &os, const Widget &w);

// @link-spec [[rule_a]] want: kNames
extern const char *const kNames[];

} // namespace ui

Q_DECLARE_METATYPE(ui::Widget *)

#endif // WIDGET_H

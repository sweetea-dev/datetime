# Go DateTime Library

一个Go语言实现的Python datetime库，提供了与Python datetime模块相似的API和功能。

## 功能特性

- **DateTime**: 完整的日期时间对象，包含年、月、日、时、分、秒、微秒
- **Date**: 日期对象，包含年、月、日
- **Time**: 时间对象，包含时、分、秒、微秒
- **TimeDelta**: 时间差对象，用于表示两个时间点之间的差值
- **TimeZone**: 时区支持
- **格式化和解析**: 支持自定义格式的时间字符串格式化和解析
- **时间运算**: 支持时间的加减运算
- **比较操作**: 支持时间对象之间的比较

## 安装

```bash
go mod init your-project
# 将datetime包复制到你的项目中
```

## 基本使用

### 创建DateTime对象

```go
package main

import (
    "fmt"
    "./datetime"
)

func main() {
    // 创建指定的日期时间
    dt := datetime.NewDateTime(2023, 12, 25, 15, 30, 45, 123456, nil)
    fmt.Println(dt.String()) // 2023-12-25 15:30:45.123456
    
    // 获取当前时间
    now := datetime.Now()
    fmt.Println(now.String())
    
    // 获取当前UTC时间
    utcNow := datetime.UtcNow()
    fmt.Println(utcNow.String())
}
```

### 使用Date对象

```go
// 创建日期
date := datetime.NewDate(2023, 12, 25)
fmt.Println(date.String()) // 2023-12-25

// 获取今天的日期
today := datetime.Today()
fmt.Println(today.String())

// 获取星期几
weekday := today.Weekday() // 0=Sunday, 6=Saturday
isoWeekday := today.IsoWeekday() // 1=Monday, 7=Sunday
```

### 使用Time对象

```go
// 创建时间
time := datetime.NewTime(15, 30, 45, 123456, nil)
fmt.Println(time.String()) // 15:30:45.123456
fmt.Println(time.IsoFormat()) // 15:30:45.123456
```

### 使用TimeDelta进行时间运算

```go
// 创建时间差
td := datetime.NewTimeDelta(5, 3661, 123456) // 5天, 3661秒, 123456微秒
fmt.Println(td.String()) // 5 days, 1:01:01.123456

// 便捷创建方法
weeks := datetime.NewTimeDeltaFromWeeks(2)
hours := datetime.NewTimeDeltaFromHours(25)
minutes := datetime.NewTimeDeltaFromMinutes(90)

// 时间运算
dt1 := datetime.NewDateTime(2023, 12, 25, 12, 0, 0, 0, nil)
future := dt1.Add(datetime.NewTimeDelta(7, 0, 0)) // 加7天
fmt.Println(future.String())

// 计算时间差
dt2 := datetime.NewDateTime(2023, 12, 26, 15, 30, 0, 0, nil)
diff := dt2.Sub(dt1)
fmt.Println(diff.String())
```

### 时间格式化

```go
dt := datetime.NewDateTime(2023, 12, 25, 15, 30, 45, 123456, nil)

// ISO格式
fmt.Println(dt.IsoFormat()) // 2023-12-25T15:30:45.123456

// 自定义格式
fmt.Println(dt.StrfTime("%Y-%m-%d %H:%M:%S")) // 2023-12-25 15:30:45
fmt.Println(dt.StrfTime("%B %d, %Y at %I:%M %p")) // December 25, 2023 at 03:30 PM
```

### 时间解析

```go
// 从字符串解析
parsed, err := datetime.StrpTime("2023-12-25 15:30:45", "%Y-%m-%d %H:%M:%S")
if err == nil {
    fmt.Println(parsed.String())
}

// 解析ISO格式
isoParsed, err := datetime.ParseISOFormat("2023-12-25T15:30:45.123456")
if err == nil {
    fmt.Println(isoParsed.String())
}
```

### 时区支持

```go
// 使用UTC时区
utc := datetime.UTC()
dtWithUTC := datetime.NewDateTime(2023, 12, 25, 15, 30, 45, 0, utc)

// 创建固定偏移时区
est := datetime.NewFixedOffset("EST", -5, 0) // UTC-5
dtWithEST := datetime.NewDateTime(2023, 12, 25, 15, 30, 45, 0, est)

fmt.Println(dtWithEST.IsoFormat()) // 2023-12-25T15:30:45-0500
```

### 时间比较

```go
dt1 := datetime.NewDateTime(2023, 12, 25, 12, 0, 0, 0, nil)
dt2 := datetime.NewDateTime(2023, 12, 25, 15, 0, 0, 0, nil)

fmt.Println(dt1.Equal(dt2))  // false
fmt.Println(dt1.Before(dt2)) // true
fmt.Println(dt1.After(dt2))  // false
```

### 替换字段

```go
original := datetime.NewDateTime(2023, 12, 25, 15, 30, 45, 123456, nil)
newYear := 2024
newHour := 20

// 只替换指定字段，其他字段保持不变
replaced := original.Replace(&newYear, nil, nil, &newHour, nil, nil, nil, nil)
fmt.Println(replaced.String()) // 2024-12-25 20:30:45.123456
```

## 支持的格式代码

在`StrfTime`和`StrpTime`中支持以下格式代码：

- `%Y` - 4位年份 (例如: 2023)
- `%y` - 2位年份 (例如: 23)
- `%m` - 月份 (01-12)
- `%B` - 完整月份名称 (例如: December)
- `%b` - 缩写月份名称 (例如: Dec)
- `%d` - 日期 (01-31)
- `%A` - 完整星期名称 (例如: Monday)
- `%a` - 缩写星期名称 (例如: Mon)
- `%H` - 24小时制小时 (00-23)
- `%I` - 12小时制小时 (01-12)
- `%p` - AM/PM
- `%M` - 分钟 (00-59)
- `%S` - 秒 (00-59)
- `%f` - 微秒 (000000-999999)
- `%z` - 时区偏移 (例如: +0000)
- `%Z` - 时区名称

## 运行测试

```bash
go test
```

## 运行示例

```bash
cd example
go run main.go
```

## API参考

### DateTime类型

- `NewDateTime(year, month, day, hour, minute, second, microsecond int, tzinfo *TimeZone) *DateTime`
- `Now() *DateTime`
- `UtcNow() *DateTime`
- `(dt *DateTime) String() string`
- `(dt *DateTime) IsoFormat() string`
- `(dt *DateTime) StrfTime(format string) string`
- `(dt *DateTime) Add(td *TimeDelta) *DateTime`
- `(dt *DateTime) Sub(other *DateTime) *TimeDelta`
- `(dt *DateTime) Equal(other *DateTime) bool`
- `(dt *DateTime) Before(other *DateTime) bool`
- `(dt *DateTime) After(other *DateTime) bool`
- `(dt *DateTime) Replace(...) *DateTime`

### Date类型

- `NewDate(year, month, day int) *Date`
- `Today() *Date`
- `(d *Date) String() string`
- `(d *Date) Weekday() int`
- `(d *Date) IsoWeekday() int`
- `(d *Date) Add(td *TimeDelta) *Date`
- `(d *Date) Sub(other *Date) *TimeDelta`

### Time类型

- `NewTime(hour, minute, second, microsecond int, tzinfo *TimeZone) *Time`
- `(t *Time) String() string`
- `(t *Time) IsoFormat() string`
- `(t *Time) StrfTime(format string) string`

### TimeDelta类型

- `NewTimeDelta(days, seconds, microseconds int) *TimeDelta`
- `NewTimeDeltaFromWeeks(weeks int) *TimeDelta`
- `NewTimeDeltaFromHours(hours int) *TimeDelta`
- `NewTimeDeltaFromMinutes(minutes int) *TimeDelta`
- `(td *TimeDelta) TotalSeconds() float64`
- `(td *TimeDelta) Add(other *TimeDelta) *TimeDelta`
- `(td *TimeDelta) Sub(other *TimeDelta) *TimeDelta`
- `(td *TimeDelta) Mul(factor float64) *TimeDelta`
- `(td *TimeDelta) Div(divisor float64) *TimeDelta`

### TimeZone类型

- `UTC() *TimeZone`
- `NewFixedOffset(name string, hours, minutes int) *TimeZone`
- `(tz *TimeZone) FormatOffset() string`

## 许可证

MIT License
# Подготовка к защите — личный учебный файл

Этот файл не включается в сдаваемый архив. Ответы подготовлены с AI: проверьте их и объясните своими словами.

## Как читать проект

main.go: package main задаёт исполняемый пакет; imports подключают fmt и четыре упражнения с console. main запускает бесконечный for; Read возвращает строку и признак успеха, !ok завершает программу. switch выбирает упражнение; return завершает main. После Run управление возвращается в цикл.

library/library.go: Book — struct с четырьмя полями. Library содержит map[string]Book: строковый ID связывается со значением Book. NewLibrary — обычная функция-конструктор, make выделяет map, & возвращает указатель. AddBook проверяет обязательные строки и существование ключа через value, exists; nil означает отсутствие ошибки. BorrowBook и ReturnBook получают копию Book из map, меняют поле и обязательно записывают копию обратно. ListAvailableBooks создаёт slice, проходит map через range и добавляет только доступные книги; порядок map не гарантирован. Run читает ID, заголовок и автора отдельными строками, проверяет ok и ошибки каждого действия.

shapes/shapes.go: Shape — интерфейс из двух методов. Rectangle, Circle, Square и Triangle удовлетворяют ему неявно, потому что у каждого есть Area и Perimeter с нужными сигнатурами. Value receiver получает копию маленькой структуры и подходит для вычислений без изменения полей. Triangle.Area использует semiperimeter и math.Sqrt по формуле Герона; Circle использует math.Pi. Run хранит разные фигуры в []Shape и вызывает одинаковые методы: это polymorphism. fmt.Printf с %.2f округляет отображение до двух знаков; вычисленное float64 не округляется заранее. strings.TrimPrefix убирает shapes. из имени типа для вывода.

company/company.go: Employee требует GetDetails() string. У штатного сотрудника хранится месячная зарплата, у почасового — ставка и часы; Sprintf возвращает отформатированную строку. map[uint64]Employee связывает ID с интерфейсным значением. ListEmployees вызывает метод интерфейса без type switch: конкретный тип определяет нужную реализацию. Параметр id служит ключом карты, ID внутри структуры — данными сотрудника; при использовании API их нужно согласовывать. Run создаёт два демонстрационных объекта и намеренно проверяет дубликат.

bank/bank.go: Transaction описывает вид и сумму операции. BankAccount хранит поля счёта, Balance и []Transaction. validAmount исключает ноль, отрицательные значения, NaN и бесконечности; Deposit также проверяет переполнение суммы. Deposit и Withdraw имеют pointer receivers: меняют оригинальный счёт, а не копию. Ошибки проверяются до изменения состояния. GetBalance только читает, поэтому использует value receiver. ParseFloat преобразует строку в число или возвращает ошибку; continue начинает следующую итерацию меню.

internal/console/console.go: один bufio.Scanner используется всеми меню, чтобы не терять заранее прочитанные данные. Scanner.Text возвращает всю строку, TrimSpace убирает внешние пробелы, внутренние остаются. Scan возвращает false при EOF или ошибке; Err различает ошибку чтения и нормальный конец. fmt.Scan читает токены и потому неудобен для названий с пробелами; игнорирование его ошибки может зациклить меню на неверном токене. Scanner имеет стандартный предел длины строки; слишком длинный ввод сообщает ошибку и завершает чтение.

Тестовые файлы используют package того же имени, testing.T и функции TestX. Fatal прекращает текущий тест, Errorf отмечает ошибку и продолжает. Табличный TestShapes проверяет несколько фигур с погрешностью 1e-9; TestBank проверяет состояние и историю, а не только отсутствие ошибок.

## Основные понятия

Packages объединяют связанные объявления; import использует путь модуля плюс каталог. Structs объединяют именованные поля. Maps хранят пары ключ/значение, их порядок обхода неизвестен. Slices — изменяемые последовательности с длиной, ёмкостью и ссылкой на массив. Arrays имеют фиксированную длину, например [3]int; в основном проекте явно не нужны. append возвращает новый заголовок slice: длина может измениться и может выделиться другой массив. Methods — функции с receiver перед именем. Pointer receiver получает адрес, value receiver — копию. Interfaces задают поведение, polymorphism выбирает реализацию метода конкретного значения. Constructors в Go — обычные функции, например NewCompany, а не специальный синтаксис. Error handling использует возвращаемое error и if err != nil. for — единственный вид цикла Go; switch выбирает ветку, обычный case не проваливается в следующий.

Если удалить присваивание результата append, выражение append само по себе будет ошибкой компиляции. Если написать _ = append(...), код скомпилируется, но сохранённая длина Transactions не изменится, и история не будет правильно обновляться. Временная замена Deposit на value receiver реально привела к падению TestBank: deposit state not saved. Копия slice всё ещё может ссылаться на общий массив, поэтому нельзя утверждать, что value receiver всегда полностью изолирует данные. Копия map тоже ссылается на общую карту: изменение её элементов обычно видно снаружи даже с value receiver; присваивание нового map полю копии — нет.

go run . компилирует и запускает программу. go build ./... проверяет сборку всех пакетов и может создавать бинарник для одиночного main. go vet ./... ищет подозрительные конструкции, например неверный формат Printf. go test ./... собирает и запускает тесты всех пакетов. gofmt форматирует исходники, но не доказывает их корректность.

## 30 вопросов с короткими ответами на английском

1. Что такое package? — A group of related Go files.
2. Где точка входа? — main in main.go.
3. Для чего import? — It makes another package available.
4. Что такое struct? — A type with named fields.
5. Тип ID книги? — string.
6. Тип ключа сотрудника? — uint64.
7. Для чего map? — Lookup by a unique key.
8. Гарантирован ли порядок map? — No.
9. Что возвращает отсутствующий ключ? — The zero value and false in a comma-ok lookup.
10. Что делает make? — It initializes a map or slice.
11. Что такое slice? — A view of an underlying array with length and capacity.
12. Чем отличается array? — Its length is part of its type.
13. Что возвращает append? — The updated slice.
14. Зачем присваивать append? — To save the new slice header.
15. Что такое method? — A function with a receiver.
16. Что означает *BankAccount? — A pointer to a BankAccount.
17. Что копирует value receiver? — The receiver value.
18. Что такое interface? — A set of required methods.
19. Нужен ли implements? — No, satisfaction is implicit.
20. Что такое polymorphism? — Calling different implementations through one interface.
21. Что такое constructor? — An ordinary function returning an initialized value.
22. Что означает nil error? — No error.
23. Для чего return? — To leave a function and optionally return values.
24. Для чего continue? — To start the next loop iteration.
25. Для чего range? — To iterate over a collection.
26. Есть ли fallthrough по умолчанию? — No.
27. Что делает %.2f? — It formats two decimal places.
28. Почему Scanner? — It reads full lines including internal spaces.
29. Что такое EOF? — The end of input.
30. Доказывают ли тесты отсутствие всех ошибок? — No, they check selected cases.

## 10 заданий: определите вывод

Каждый фрагмент выполняется внутри main с import fmt, если не указано иное.

1. `x := 2; fmt.Println(x * 3)` — `6`.
2. `a := []int{1}; a = append(a, 2); fmt.Println(len(a))` — `2`.
3. `a := []int{1}; _ = append(a, 2); fmt.Println(len(a))` — `1`.
4. `m := map[string]int{}; fmt.Println(m["x"])` — `0`.
5. `m := map[string]int{"a": 1}; _, ok := m["b"]; fmt.Println(ok)` — `false`.
6. `a := [2]int{1, 2}; b := a; b[0] = 9; fmt.Println(a[0])` — `1`.
7. `a := []int{1, 2}; b := a; b[0] = 9; fmt.Println(a[0])` — `9`.
8. `x := 1; p := &x; *p = 5; fmt.Println(x)` — `5`.
9. `for i := 0; i < 3; i++ { fmt.Print(i) }` — `012` без перевода строки.
10. `switch 1 { case 1: fmt.Print("A"); case 2: fmt.Print("B") }` — `A`.

## 20 вопросов по проекту

1. Почему map книг? — It supports lookup by ID.
2. Почему slice транзакций? — It preserves operation order.
3. Что делает NewLibrary? — It initializes the book map.
4. Зачем записывать book обратно? — Map lookup returns a Book copy.
5. Что запрещает AddBook? — Duplicate IDs and empty required fields.
6. Что запрещает BorrowBook? — Missing or already borrowed books.
7. Что запрещает ReturnBook? — Missing or available books.
8. Что фильтрует ListAvailableBooks? — Borrowed books.
9. Где формула Герона? — Triangle.Area in shapes/shapes.go.
10. Площадь треугольника 3-4-5? — 6.00.
11. Периметр Rectangle 3×4? — 14.00.
12. Какие методы Shape? — Area and Perimeter.
13. Как считается почасовая зарплата? — HourlyRate times HoursWorked.
14. Где полиморфизм сотрудников? — ListEmployees calls GetDetails through Employee.
15. Что меняет Deposit? — Balance and Transactions.
16. Меняет ли отказ историю? — No.
17. Можно ли снять весь баланс? — Yes.
18. Как выйти из подменю? — Enter zero or end input.
19. Что выявил эксперимент? — A value receiver did not save deposit state.
20. Что осталось для сдачи? — Verified module identity, a second real Git day and the final named archive.

## Практика перед защитой

В отдельной ветке или копии: добавьте книгу и проследите её состояние при двух выдачах; добавьте тест возврата неизвестной книги; поменяйте сумму депозита в TestBank и объясните ожидаемый баланс; добавьте вторую окружность в демонстрацию; измените GetDetails, чтобы печатать ставку и часы; намеренно замените Deposit receiver и посмотрите тест; сравните копирование массива, slice и map; добавьте проверку отрицательных размеров фигур, сначала описав желаемую политику. После каждого изменения запускайте gofmt и go test ./.... Не реализуйте порядок добавления книг в сдаваемой версии без отдельного решения: Question 4 просит только описание. Пройдите каждый файл построчно: назовите тип каждой переменной, причину проверки ошибки, место изменения состояния и условие выхода из каждого цикла.

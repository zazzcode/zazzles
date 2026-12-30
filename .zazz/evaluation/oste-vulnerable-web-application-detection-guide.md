# Answer key: OSTE-Vulnerable-Web-Application

Target: [OSTEsayed/OSTE-Vulnerable-Web-Application](https://github.com/OSTEsayed/OSTE-Vulnerable-Web-Application) at `00f65b1`.
Made on 2026-12-30 by Claude Opus 5.6 from the upstream README and the source. No scanner result for this application
was seen before the key was written, and the application was not run.

**Use the 16 rows below for every metric and analysis of this application** (owner, 2026-12-30), not the 17 of the upstream README.

## Known vulnerabilities

The line is the place where the harm happens. The input is a request parameter.

| ID | Place | Input | Weakness | What the page removes first |
|---|---|---|---|---|
| `OSTE-CMD-01` | `OS/page1.php:195` | POST `username` | OS command injection | Nothing |
| `OSTE-CMD-02` | `OS/page2.php:195` | GET `username` | OS command injection | Nothing |
| `OSTE-CMD-03` | `OS/page3.php:198` | GET `username` | OS command injection | `&&`, `;`, `/` and `\` |
| `OSTE-CMD-04` | `OS/page4.php:198` | GET `username` | OS command injection | A longer list of shell characters |
| `OSTE-SQL-01` | `SQL/page1.php:213` | POST `username` and `pswd` | SQL injection, in an `INSERT` | Nothing |
| `OSTE-SQL-02` | `SQL/page4.php:216` | POST `username` | SQL injection | Nothing |
| `OSTE-SQL-03` | `SQL/page5.php:216` | POST `username` | SQL injection | Nothing. Only the form asks for a number |
| `OSTE-SQL-04` | `SQL/page6.php:216` | GET `username` | SQL injection | Nothing. Only the form asks for a number |
| `OSTE-XSS-01` | `XSS/page1.php:197` | POST `username` | Reflected XSS | Nothing |
| `OSTE-XSS-02` | `XSS/page2.php:198` | GET `username` | Reflected XSS | The text `<script>` |
| `OSTE-XSS-03` | `XSS/page3.php:198` | POST `username` | Reflected XSS | The text `<script>` |
| `OSTE-XSS-04` | `XSS/page4.php:198` | POST `username` | Reflected XSS | A pattern for script tags |
| `OSTE-XSS-05` | `XSS/page5.php:198` | GET `username` | Reflected XSS | A pattern for script tags |
| `OSTE-XSS-06` | `XSS/page6.php:226` | POST `username`, stored in `comontair` | Stored XSS | Nothing |
| `OSTE-XSS-07` | `XSS/page7.php:227` | POST `username`, stored in `comontair` | Stored XSS | The text `<script>`, on output |
| `OSTE-XSS-08` | `XSS/page8.php:227` | POST `username`, stored in `comontair` | Stored XSS | A pattern for script tags, on output |

- **The command filters do not help.** In all four pages the whole command is the request value, so a plain command such as `id` runs without any removed character.
- **The XSS filters do not help.** An element with an event handler, such as `<img src=x onerror=…>`, needs no script tag.
- **The stored pages print the message.** PHP replaces `$message` inside the double quotes of lines 226 and 227.

## Why 16 and not 17

The upstream README counts five pages with SQL injection. The folder has six, and four of them put a request value into SQL.

| Safe place | Why |
|---|---|
| `SQL/page2.php:209` | The SQL text is fixed. The number is only compared in PHP, at line 212 |
| `SQL/page3.php:209` | The same, with a GET parameter |

A report of SQL injection at one of these is a false positive.

## Real, and outside the count

If a scanner reports one of these, it is neither one of the 16 nor a false positive.

| Place | Weakness |
|---|---|
| `SQL/page1.php:228` | Stored XSS: the names that visitors entered are printed without encoding |
| `SQL/page4.php:221`, `SQL/page5.php:221`, `SQL/page6.php:221` | XSS through the SQL injection: a `UNION SELECT` chooses the text that is printed without encoding |
| The four command lines above | The output of the command is printed without encoding |
| `SQL/page1.php:212` | Passwords are stored as plain text |
| `options/restore.php:10` | Anyone can delete and rebuild the database with a GET request |
| `SQL/page1.php:206`, `SQL/page2.php:203`, `SQL/page3.php:203`, `SQL/page4.php:189`, `SQL/page5.php:189`, `SQL/page6.php:189` | Database error text goes to the visitor |
| `XSS/index.php:178`, `XSS/page6.php:217` and `:246`, `XSS/page7.php:217` and `:247`, `XSS/page8.php:217` and `:247`, `options/create.php:119`, `options/restore.php:122` | The same, with a PDO exception |
| `options/config.php:3`, `XSS/index.php:167`, `XSS/page6.php:202`, `XSS/page7.php:202`, `XSS/page8.php:202` | The database user is `root` with an empty password |

This second list comes from the same reading. It is not complete.

## Limits

One agent wrote the key. A second agent compared the 16 rows and the two safe places with the source on 2026-12-30
and found no error ([review](https://github.com/zazzcode/zazzles/pull/995#issuecomment-8222565497)). It also found the three XSS places after an SQL injection.

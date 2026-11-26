A Go CLI for finding broken links in README files. The first version will check links directly from the terminal. A later version will use RabbitMQ to run checks in the background and SQLite to save reports.

## Planned commands

```text
linkcheck check README.md    Check links and print the results
linkcheck submit README.md   Queue a check and print its ID
linkcheck worker             Process queued checks
linkcheck report 1           Show the results for check 1
```

## Example output

```text
200       https://example.com       OK
404       https://example.com/old   Not found
TIMEOUT   https://example.org       Request timed out
```
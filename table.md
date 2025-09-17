# Wazuh Syscheck (FIM) Attributes

| Attribute             | What it does |
|------------------------|--------------|
| `<directories>`        | Defines which directories Wazuh should monitor for file changes. |
| `check_all`            | Enables all checks (size, perms, owner, group, hashes, inode, etc.). |
| `check_sum`            | Monitors file checksums (hashes like md5, sha1, sha256) to detect content changes. |
| `check_size`           | Monitors file size changes. |
| `check_perm`           | Monitors file permission changes. |
| `check_owner`          | Monitors changes in file ownership. |
| `check_group`          | Monitors group ownership changes. |
| `check_inode`          | Monitors inode changes (file metadata). |
| `report_changes`       | Saves a copy of changed files for forensic analysis. |
| `<realtime>`           | Enables immediate detection using OS-level hooks. |
| `<frequency>`          | Defines how often (in seconds) Wazuh performs a periodic scan. |
| `<scan_time>`          | Runs a scan at a specific time of day. |
| `<scan_day>`           | Runs a scan on specific day(s) of the week. |
| `<ignore>`             | Excludes certain files or directories from monitoring. |
| `<nodiff>`             | Prevents storing copies of modified files (useful for sensitive data). |

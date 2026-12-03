### 1.0.1.10
* Changed Queue card title to "1. https://t.me/channel/123 (dl)" format
* Improved Queue status badge (Waiting / Downloading / Completed) with rounded colored style
* Added status accent bar and labeled Progress / Speed / ETA / Size / File columns with high-contrast text to Queue card
* Added Persistent Queue — automatically save unfinished tasks
* Restore pending queue on application startup
* Resume restored queue manually with Start Queue
* Preserve active task for retry after application exit
* Add Clear Completed button
* Add Paste Links button
* Add Open file / Open folder buttons to completed Queue cards
* Add Queue summary line (completed / running / waiting / failed counts, total downloaded size, working time) and add it to the queue finished notification
* Remove the extra right gutter in the Home form scroll area (the window has a fixed minimum size now)

### 1.0.1.9
* Added Clear Completed button to the Queue page (removes finished cards, safe while the queue is running)
* Added Paste Links (Download task): paste many Telegram links at once, one queue task per link, duplicates removed
* Added Auto-retry for failed Queue tasks (Settings > Queue: Off / 1 / 2 / 3 / 5 times, waits 5s, 10s, 15s... between attempts)
* Added Retry button on failed Queue cards (runs next if the queue is running, otherwise on Start Queue)
* Fixed Start Queue re-running completed cards that sit after a failed card
* Fixed startup with no Telegram account: Manage Accounts now opens directly instead of only the Settings dialog
* Added drag and drop reordering of Queue cards (grip handle on the left, cyan highlight and drop line, Motrix Next style)
* Fixed Queue stuck on "Downloading" after 100% (second and later Start Queue runs never advanced to the next task)
* Fixed After Action (Shutdown / Reboot / Sleep): the countdown now restores a minimized window and brings it to the front

### 1.0.1.8
* Added Fetch Preview
* Fixed Fetch Preview Layout
* Fixed Queue Notification Logic
* Added Queue Details
* Added Queue Card Progress bar
* Changed Slim Progress bar
* Change Home and Queue and added Icon
* Added tg-dlp Not found new run button
* Added Auto Account Management Open
* Fixed minimum windows size
* Added Queue Button Icons



### 1.0.1.7
* Added Task builder
* Added command-integration
* Fixed Global Toolbar
* Fixed Scrollbar Spacing
* Moved Progress bar and Log to Queue
* Make Info Fetch Logic
* Make Compact Layout

### 1.0.1.6
* Fixed Notification Delay
* Fixed PTY & Process Management — Process Cleanup and Synchronization
* Fixed Concurrency — Goroutine and Race Condition
* Optimize Performance — Scanner, UI Refresh, File I/O
* Fixed Notification Logic
* Added Single Source of Truth (SSOT) ### Management System


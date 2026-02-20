# cleanup-old-files

This is just a dumb little app to clean up log files that haven't been touched
after several days. This was for a service which automatically rotated its own
logs, however it would not clean them up at all.

This is just a simple app that on an hourly interval will check for any
matching files that haven't been modified in several days and remove ones over
the threshhold.

# gecko -- exercises in programming style in golang

## pipeline

The regex in an earlier version has been replaced with an explicit check for suitable characters -- this may not handle non-ascii characters correctly. This improved performance by roughly 50%. A cpu profile showed the regex to be the bottleneck. In the current version, map lookups are the chief consumer of cpu time.



### end

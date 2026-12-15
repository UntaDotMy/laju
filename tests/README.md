# Tests

Test programs are written in Laju. Each program returns exit code 0 on
success and a non-zero code on failure once a compiler stage can build
and run it. Until the seed and first self-hosted stage exist, these
programs define expected behaviour and are audited as Laju source; they
are not yet executed by continuous integration, and no pass result is
claimed for them.

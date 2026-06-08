**Q1:** This creates a local mutex that is visible only in the goroutine it is called in.

**Q2:** Deadlock. One of the goroutines locks product A, then the other tries to lock it. The unlock never happens.

**Q3:** When we release the lock, other goroutines can modify the data, so the check between lock operations can become invalid. I’m not sure, but I think running with the -race flag may show that everything is okay.

**Q4:** I don’t have enough experience with concurrency, but I think that race checks may catch most data races. However, it does not guarantee that bugs like the one in the previous question will not appear.
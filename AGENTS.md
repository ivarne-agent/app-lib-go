This is a research repo. Update any file at will and commit and push when you are done

The goal is to find out what it takes to write a Go runtime for Altinn apps: a Go counterpart to `Altinn.App.Core` and `Altinn.App.Api`, so that apps can be written in Go. The research is in /research, design decisions in /design and the runtime spike in /app, /internal and /examples, with the summary and open questions in /README.md

Keep a list of oddities in the .NET implementation in /docs/dotnet-oddities.md, so the owner can evaluate whether each is a bug in the .NET version. Add an item whenever a port finds .NET behaviour that looks wrong or surprising, whether the Go code mirrors it or not, with the .NET file and line and what the Go port does. For expressions, check whether a shared test in /testdata/expression-tests enforces the behaviour and name the test, or say that none does.

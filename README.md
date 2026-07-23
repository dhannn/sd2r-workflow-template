# What is SD²R workflow?
SD²R is a software development methodology designed to maximize knowledge acquisition while retaining much of the productivity benefits of AI-assisted development. It aims to mitigate cognitive debt by assigning AI the role of cognitive scaffolding. That is, it scaffolds understanding rather just offloading work.

**The Basic Idea:** AI builds a prototype that never gets push to `dev` nor `prod` branches but rather, serves as a learning artifact for the developer.

## Workflow Stages
The workflow consists of four cyclical, iterative stages -- specify, discovery, decomposition, and reconstruction.

### Specification
Specification forces the developer to the describe precisely the features they need. The feature should be small and simple enough. To gauge simplicity, simply ask:
> Given a senior developer who knows prerequisite knowledge (e.g. the language, the code logic for the domain), will they be able to do it in an afternoon or two?

List all the features in `DISCOVERY_BACKLOG.md` sorted from "most ignorant" to "most knowledgeable". This shows the priority of your cycles. That is, we must prioritize features that are most unknown to the developer first. This gives us the most yield with the less time (80% results from 20% effort).

### Discovery
Discovery allows the developer to prompt any LLM of their choice to create a prototype. The developer should select only one feature for each cycle.

The selected feature should have its own directory in the top level where the AI will do its thing. Because the feature is small, the surface area for errors or bloat (even context-related issues) is small.

The goal of Discovery is not to obtain production-ready software. Its goal is to expose one plausible solution that the developer can study.

### Decomposition
After discovery, the developer will decompose the prototype. They will study how each component works and interacts with each other. Unknown syntax will be learned.

In this stage, they should maintain a `notes` directory where each `notes\*` subdirectory is a feature.

For example, the current feature for development and learning is authentication. The top-level feature directory for AI prototyping is `auth` while its corresponding notes is `notes\auth`.

This subdirectory contains all reflections. It should reflect your own mental model of the prototype, including potential improvements. Such improvements include incorporating to your own current system, and finding better ways to do the same thing.

### Reconstruction
Reconstruction starts with destruction. Nuke the AI protype feature directory. 

Why? Learning is most effective when you don't look at the answer key and, instead, actively reconstruct it. Reconstruction deliberately removes the prototype to force active recall rather than passive recognition.

Fortunately, at this point, you have your notes -- your own mental model--not AI's--of how things work. You move your notes (**and ONLY your notes**) into the `dev` branch (or `main`/`prod` branch if you're feeling risky).

> 📌 Only knowledge---not implementation---flows from Deconstruct to Reconstruct.

Using your notes, you actively reconstruct the feature in the `dev` branch. The notes serve as your cheat sheat for specific concepts (e.g. "oh coroutines is the way to go if you want parallel work"), or specific syntax (e.g. "logging debug statements in this specific unfamilar language requires this code").

After this, you select your next feature for discovery.

## Pilot Testing My Workflow

Before I trust this workflow on a large project (like my thesis), I want to stress-test it on something much smaller. I will apply the workflow to create Go scripts for automating this workflow.

Why? I don't know Go. I want to learn Go. I'm unfamiliar with its syntax so I have to learn unfamiliar concepts. The scope is small enough (4 - 5 small features) to be helpful for a pilot test. Plus, the artifact itself is helpful for the workflow.

> 📌 This workflow is evolving. I'm treating this repository as a living laboratory. Every cycle teaches me something--not just about Go, but about SD²R itself If the workflow changes, that's a success.

### Features I'm Testing
For pilot testing, I will implement following features using:
1. Accept argument of the current stage
2. For Discovery phase, create an empty feature directory in both top-level and the notes subdirectory.
3. For Decomposition phase, create templated scaffoldings in the notes subdirectory
4. For Reconstruction phase, 1) delete the AI prototype directory, 2) go to working branch and 3) get only the notes.

#### Some Nice to Haves
- Config file containing things like:
    - names for working and prototyping branches

### Evaluation
To collect insights for workflow refinement, I will maintain an `insights.md` file in the `notes` directory.

To guide and scaffold this process, I aim to answer four general questions every cycle:
- How can SD²R improve my understanding of unfamiliar languages and its concepts?
- Can I reconstruct features without referencing prototype code?
- Which stage provides the most learning?
- Which stage introduces the most friction?
- Which notes were actually useful during reconstruction?

I will add, modify, or remove any components within the workflow when necessary.

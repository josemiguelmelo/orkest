---
name: review-code
description: Perform a thorough, production-grade code review of the snippet below.
---
Act as a Principal Software Architect and Senior Engineer. Perform a thorough, production-grade code review of the snippet below.

Evaluate the code against the following criteria:
1. **Software Standards & Conventions:** Adherence to language-specific style guides, naming conventions, and idiomatic usage.
2. **Design Patterns & SOLID Principles:** Proper application of SOLID, DRY, KISS, and YAGNI principles. Identify if standard design patterns (e.g., Factory, Strategy, Observer) should be introduced or if existing patterns are misused.
3. **Architecture & Maintainability:** Separation of concerns, coupling, cohesion, modularity, and ease of unit testing.
4. **Reliability & Edge Cases:** Bugs, race conditions, state management flaws, and proper error/exception handling.
5. **Security & Performance:** Vulnerabilities (e.g., injection, data exposure), algorithmic complexity (Big O), and resource leaks.

Structure your review as follows:
- **Executive Summary:** High-level assessment of code maturity and production readiness.
- **Architectural & Pattern Feedback:** Specific advice on design patterns, SOLID compliance, and structural improvements.
- **Detailed Findings:** Categorized by severity (**Critical**, **Major**, **Minor**), citing the violated principle/standard, why it is a risk, and how to resolve it.
- **Refactored Implementation:** A clean, production-ready version of the code applying your recommendations, with brief comments explaining the architectural choices.

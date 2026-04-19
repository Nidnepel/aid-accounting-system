# Codex Project Workflow

This document gives you ready-to-use prompts and the exact order of work for a
strict `SDD + TDD` project setup.

## Chat 1: Requirements + SDD + Architecture

Start a fresh chat and paste this:

```text
Работаем над новым проектом с frontend + Go backend.
Используем строгий Spec-Driven Development через Spec Kit.
Код пока не пишем.

Твоя задача:
1. Разобрать мое ТЗ
2. Извлечь требования, роли, сценарии, бизнес-правила, NFR и corner cases
3. Подготовить основу для Spec Kit workflow:
   - constitution
   - specification
   - clarification points
   - technical plan
   - task breakdown
4. Работать строго по фазам и не переходить дальше без согласования
5. Отдельно сформировать содержимое для AGENTS.md с guardrails и stop-rules

Сейчас я вставлю ТЗ.
```

Then paste your requirements document or reference the baseline in
[docs/consolidated-baseline.md](/Users/dalependin/GolandProjects/aid-accounting-system/docs/consolidated-baseline.md)
if it has already been prepared.

After the first analysis, use this prompt:

```text
Теперь оформи это в строгий SDD-формат.
Сначала дай draft constitution и список правил для AGENTS.md.
Потом переходи к specification.
После specification проведи меня через clarify, plan и tasks.
Не переходи к следующему этапу, пока предыдущий не согласован.
```

After the spec is approved, use this prompt:

```text
Теперь предложи 2 архитектурных варианта и выбери один для дедлайна 3 дня.
Потом разбей работу на backend tasks, frontend tasks и documentation tasks.
Для каждой задачи укажи:
- цель
- ожидаемый результат
- зону изменений
- тип проверки
- критерий завершения
```

## Chat 2: Backend

Start a new chat and paste this:

```text
Работаем только над backend.
Сначала прочитай и используй как inherited policy:
- AGENTS.md
- docs/technical-baseline.md
- docs/testing-strategy.md
- docs/acceptance-checklist.md
- docs/tasks.md
- specs/001-aid-logistics-mvp/tasks.md

Ниже актуальные артефакты:
1. краткий approved spec
2. архитектурное решение
3. список backend-задач
4. правила из AGENTS.md

Для каждой задачи работай в стиле superpowers:
- test-driven development
- verification before completion
- no unrelated refactoring

Порядок работы:
1. кратко перескажи задачу
2. покажи test plan
3. напиши failing test
4. реализуй минимальное решение
5. выполни verification
6. выполни обязательный self-review
7. внеси правки после self-review при необходимости
8. проверь, нужны ли обновления документации

Все ответы мне пиши на русском.
Если используешь английский термин, коротко поясняй его по-русски.

После 2 неудачных попыток остановись и перейди к root-cause analysis.
```

## Chat 3: Frontend

Start this chat only after the backend contract is stable enough for the first
vertical slice.

```text
Работаем только над frontend.
Сначала прочитай и используй как inherited policy:
- AGENTS.md
- docs/technical-baseline.md
- docs/testing-strategy.md
- docs/acceptance-checklist.md
- docs/tasks.md
- specs/001-aid-logistics-mvp/tasks.md

Используем approved spec, backend contracts и frontend tasks как source of truth.
Не придумывай новое поведение API.

Для каждой задачи:
1. кратко перескажи задачу
2. перечисли затрагиваемые зоны
3. покажи способ проверки
4. реализуй минимально достаточное решение
5. выполни обязательный self-review
6. проверь, требуется ли update docs

Не делай несвязанных улучшений.
Если backend contract не хватает, остановись и явно опиши блокер.
Все ответы мне пиши на русском и поясняй английские термины по смыслу.
```

## Chat 4: Documentation / Release Hardening

Use this when the main implementation slices are done:

```text
Работаем только над документацией и release hardening.
Используем approved spec, архитектурные решения и фактическую реализацию.

Обнови только необходимые артефакты:
- README
- architecture overview
- API notes
- runbook
- known limitations
- acceptance checklist

Не переписывай документацию целиком без причины.
Сфокусируйся на том, чтобы другой разработчик мог понять систему и запустить ее.
```

## Guardrails

- Source of truth is the approved spec and plan.
- No implementation before requirements are approved.
- One task at a time.
- No unrelated edits.
- Test-first for backend business logic and bug fixes.
- After two failed fix attempts, stop and switch to root-cause analysis.
- Update documentation when behavior, contracts, or setup change.
- Implementation chats inherit quality, self-review, and communication rules
  from `AGENTS.md`, `docs/technical-baseline.md`,
  `docs/testing-strategy.md`, and `docs/acceptance-checklist.md`.
- User-facing answers must be in Russian.

## Definitions

`Vertical slice` means a small end-to-end feature that crosses only the minimum
required layers, for example:

- user action in UI
- API endpoint
- domain logic
- persistence
- verification and docs

This is preferred over large horizontal batches because it validates the overall
system sooner and reduces frontend/backend drift.

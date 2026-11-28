# News Publishing Policy

This file is the source of truth for every article added to this repository, whether the work is performed manually or by automation. Read it before selecting, writing, importing, or publishing news.

## Editorial queue (Go newsroom)

`apps/server-go`'s newsroom (`internal/collector`, `internal/newsroom`, `internal/publisher`) is the eventual replacement for the legacy Node importer described below. It works as an editorial queue, not a direct publisher:

- Collection never publishes. The collector fetches the approved feeds below, applies this policy, and stores every item that passes as a pending candidate for review. A rejected candidate is never collected again.
- An editor selects candidates for publishing in the Omni Control app.
- The automatic editor prefers original reports from primary sources already recognized by `internal/content.IsPrimaryFeed`. Those candidates carry `original: true` in its input.
- Automatic picks require both a publish decision and a significance score of at least 7 for original reports, or 8 for press rewrites. All other selection rules still apply.
- Selected candidates publish one at a time, spaced by a random delay (default 30-40 minutes, configurable) from the previous publish, and the publisher additionally enforces a minimum gap equal to the configured minimum since the last publish before it will claim the next candidate.
- The Node importer and its external scheduler (see "Daily automation contract" below) remain the active publisher in production until the Go publisher is enabled there, a later phase. **The two must never run at the same time**, since running both concurrently risks duplicate or conflicting publishes.

## Source selection

Use RSS items from these publications only:

| Publication | Feed |
| --- | --- |
| TechCrunch | `https://techcrunch.com/feed/` |
| The Verge | `https://www.theverge.com/rss/index.xml` |
| Ars Technica | `https://feeds.arstechnica.com/arstechnica/index` |
| WIRED | `https://www.wired.com/feed/rss` |
| Engadget | `https://www.engadget.com/rss.xml` |
| BleepingComputer | `https://www.bleepingcomputer.com/feed/` |
| The Register | `https://www.theregister.com/headlines.atom` |
| MIT Technology Review | `https://www.technologyreview.com/feed/` |
| VentureBeat | `https://venturebeat.com/category/ai/feed` |
| 404 Media | `https://www.404media.co/rss/` |
| Rest of World | `https://restofworld.org/feed/` |
| Decrypt | `https://decrypt.co/feed` |
| The Decoder | `https://the-decoder.com/feed/` |
| ZDNET | `https://www.zdnet.com/topic/artificial-intelligence/rss.xml` |
| InfoQ | `https://feed.infoq.com/ai-ml-data-eng/` |
| IEEE Spectrum | `https://spectrum.ieee.org/feeds/topic/artificial-intelligence.rss` |
| SiliconANGLE | `https://siliconangle.com/category/ai/feed/` |
| AI Business | `https://aibusiness.com/rss.xml` |
| ScienceDaily | `https://www.sciencedaily.com/rss/computers_math/artificial_intelligence.xml` |
| CNBC | `https://www.cnbc.com/id/19854910/device/rss/rss.html` |
| Computerworld | `https://www.computerworld.com/feed/` |
| The Next Web | `https://thenextweb.com/feed` |
| BBC News | `https://feeds.bbci.co.uk/news/technology/rss.xml` |
| 9to5Google | `https://9to5google.com/feed/` |
| 9to5Mac | `https://9to5mac.com/feed/` |
| Tom's Hardware | `https://www.tomshardware.com/feeds/all` |
| TechRadar | `https://www.techradar.com/feeds/articletype/news` |
| Gizmodo | `https://gizmodo.com/feed` |

- Never use Hacker News as a source or discovery feed.
- Do not create or publish a Deals category.
- Reject retail deals, coupons, sales roundups, buying guides based on discounts, preorder offers, bonus offers, "last chance" pitches, and other promotional items. Do not reject a business transaction merely because its headline uses `deal` to describe an investment, acquisition, partnership, or infrastructure agreement. Apply promotional checks to both the RSS headline and normalized canonical URL words.
- Reject product reviews, hands-on pieces, buying guides, editorial roundups, and recurring mixed-topic columns such as Installer. The site publishes news, not review or recommendation content.
- Reject Show HN posts, PDFs, videos presented as the item itself, abstracts, arXiv-style entries, and obviously old reposts.
- A manual article must also originate from one of the approved RSS feeds. A permitted domain by itself is not enough.
- Exception for explicit human approval: an article that was presented from an approved feed and explicitly selected by Ozan may still be imported after it ages out of that feed's current item window, but only through the dedicated `--approved-aged-out` path with its approved source headline and original publication timestamp. Those assertions must match authoritative metadata fetched from the canonical article page, the item must be no more than seven days old, and it must pass every other source, AI-topic, format, accessibility, image, content, and duplicate check. This exception never applies to automatic imports or unapproved substitutes.
- **Every publication path is AI-only.** Both automatic and manual imports must have an explicit AI signal in the RSS headline, a specific AI section in the canonical URL, or "ai" as a whole word of the canonical URL path. Accepted headline signals include AI, artificial intelligence, machine learning, LLMs, chatbots, major AI labs, models, and assistants (such as OpenAI, Anthropic, DeepMind, GPT, Claude, Gemini, Llama, Mistral, Grok, Perplexity, and Copilot), neural networks, foundation or frontier models, agentic AI, MCP, qualified agents (coding, software, autonomous, open-source, browser, or computer-use agents), humanoid robots, robotaxis, and self-driving or autonomous vehicles. A bare "agent" or "robotics" is not enough.
- Generic technology signals such as software, cybersecurity, chips, apps, startups, robotics, or a `/tech/` section are not sufficient unless the story is clearly about AI.
- General technology, science, space, entertainment, business, and other non-AI stories must be rejected even when they appear in an approved publication's RSS feed.
- AI classification must fail closed: if AI relevance is unclear, skip the story rather than using it to fill a scheduled slot or allowing a manual bypass.
- Preserve the canonical source URL. Do not replace it with a search result, aggregator, tracking URL, or home page.

Before writing, confirm both of these are new:

1. The canonical `source_url` is not already stored.
2. The generated article slug is not already stored.

Repeat both checks immediately before insertion. A rewritten headline can produce a different final slug, so check the final slug too.

## Writing contract

Rewrite the source into an original, human-sounding article. Do not copy the source article or closely imitate its phrasing.

- Preserve facts, names, numbers, dates, and quotations accurately.
- Never invent a quotation, statistic, motive, consequence, or unsupported detail.
- Use a conversational but factual voice, as if explaining the story to a friend.
- Prefer short, punchy sentences. Remove filler.
- Never use an em dash.
- Do not use the phrases `In a move that` or `It remains to be seen`.
- Do not describe a development as `groundbreaking`, `revolutionary`, or `game-changing`.
- Write a short, direct, factual, non-clickbait headline.
- Re-run the promotional-language check against the rewritten headline. A rewrite must never turn an accepted source headline into promotional copy.
- Write one plain-sentence excerpt with no HTML and no more than 180 characters.
- Write a TL;DR of exactly three plain sentences, each no more than 140 characters, giving the key facts in order of importance, and one plain "Why it matters" sentence of no more than 200 characters that says only what the source reporting supports. Both keep any limit the source puts on a claim, such as the test, place or source it applies to. Both are optional: a summary that breaks these rules or the writing contract is dropped, not published, and the article still publishes. They are stored in `article_summaries`, never in the article body.
- Target 150 to 800 words, generally in 5 to 12 paragraphs.
- Start with a clear lede explaining what happened.
- Include relevant context and background.
- Explain industry implications without presenting speculation as fact.
- End by explaining the next known step. If no next step is known, say only what can be supported by the source.
- Article body HTML may contain `<p>` and optional `<h2>` elements only.

If the available reporting cannot support a complete, accurate article, skip the item. Never publish a raw feed excerpt, an unrevised source body, or an AI response that fails validation.

## Original article analysis

- `ANALYSIS_ENABLED` defaults off. A separate worker checks one published article from the last 14 days every `ANALYSIS_INTERVAL` (default 10 minutes), with at most two failed attempts per article.
- Optional "What this means" blocks contain 80-150 words in 2-4 sentences: context from our earlier same-topic coverage, supported implications, or the next concrete milestone already reported.
- Every analysis sentence must be directly traceable to a specific statement in the article or a supplied related excerpt. Prefer concrete past-coverage context; watch blocks use only stated future milestones, and implications require the article to name who is affected and how. No inferred motives, strategy, causal conclusions, market effects, outside knowledge, invented facts, hype, em dashes, or source outlet names.
- The TL;DR, why-it-matters line and first paragraph are explicitly supplied as `do_not_repeat`. Skip rather than stretching or paraphrasing those facts.
- An independent checker verifies every sentence against the article and up to five earlier published same-topic excerpts. Related items naming a news outlet in their title or excerpt are excluded before choosing those five.
- A checker rejection allows exactly one revision using its reason and the same evidence, followed by style and independent factual checks again. A second rejection, a writer skip, or a style violation records a final skip without analysis text. Generation/check errors record a failed attempt; the one revision is part of that attempt. The dry-run command shows every draft and verdict.
- Only ready analysis reaches the public single-article API and page. It may link to 0-3 of the supplied past articles, resolved to published titles; context requires a supporting link. There are no source links or credits in analysis.

## Attribution and publication

- Preserve the publication name in `source`.
- Preserve the canonical original article URL in `source_url`.
- Attribution belongs in those fields. Do not append a source or sources line to the article body.
- The source is kept only for duplicate checks and the dashboard. Never show it on the website: the public article API omits `source` and `source_url`.
- Insert imported articles with `status = published`.
- Use `TechNews Editorial` as the author. Do not invent journalist identities or rotate fictional personas.

## Images

These rules apply to the Go publisher (`internal/illustration`, backed by `internal/media`'s S3 storage). The legacy Node importer on `main` still hotlinks the source `og:image` and is not held to these rules until it is retired.

1. Every published featured image is stored in the S3 feature image bucket we own, as WebP under `<S3_FEATURE_IMAGE_PREFIX>/YYYY/MM/<slug>-<content-hash>.webp` (prefix defaults to `features`); the complete verified public URL is saved as the article's featured image. Nothing is hotlinked.
2. `FEATURED_IMAGE_CHAIN` lists the providers tried in order: `photo` (a real, credited photo: a freely licensed Wikimedia Commons photo, or the maker's own official image), `codex` (Codex CLI image generation on the ChatGPT plan), `gemini` (`GEMINI_IMAGE_MODEL`) and `source` (a copy of the source's own image). `FEATURED_IMAGE_SOURCE=generate|source` is the legacy spelling of a one-provider chain. A provider that fails, or whose images all fail review, hands over to the next one. `photo` may not be the only provider.
3. The source `og:image` (or feed image) is fetched into memory with an image content-type check, a size cap, a request timeout and a guard against private addresses. For analysis and the collage it may be written to a per-run temporary directory that is deleted when the run ends; it is never uploaded except by the `source` provider.
4. Rules 4 to 6 apply to generated images only. Before generating, an analyzer (Codex or the Gemini vision model, `FEATURED_IMAGE_ANALYZER`) reads the headline, summary and source image and returns a strict JSON brief: scene, foreground, background, mood, one of the house styles in `internal/illustration/styles`, and any clearly identifiable, newsworthy public figure named in the story. The brief uses a visual metaphor and never asks for logos, brand names, readable text, flags, national emblems, coats of arms, real people or likenesses. A public figure's name is removed from the brief before it reaches an image model.
5. Every image prompt carries the brief, the house style and these rules: 16:9 landscape; no text, letters, numbers, logos, flags, national emblems, coats of arms, watermarks, UI or screens; no real people or recognizable faces.
6. Every generated image passes an automated compliance check with the Gemini vision model before use. It is rejected for readable text (small non-readable glyphs are fine), a logo or watermark, a flag, national emblem or coat of arms, a recognizable real person (generated figures must be anonymous), or injury or violence the article does not state. The check fails closed: an unparsable, incomplete or errored verdict counts as non-compliant and the provider regenerates with a correction, within its budget (Codex 2, Gemini 3).
7. Public-figure collage: when the analyzer sees the named public figure in the source photo, the person is cut out of it with the Vision cut-out tool (`CUTOUT_BIN`) and pasted, unaltered apart from scaling, onto a generated background with a white sticker outline. The background is reviewed before the photo is pasted on. A missing or poor cut-out falls back to the normal illustration without anyone's likeness. Faces are never re-created by an AI model.
8. The illustration must match the specific subject and factual tone of the article. It must never depict facts, events, products or people that the article does not support.
9. Fail closed. If every provider fails, or the upload or public retrieval verification fails, the article is not published and there is no placeholder. A chain whose failures are all rejections or missing images marks the candidate failed; a login or configuration problem (for example "Codex needs re-login") keeps the candidate's attempts.
10. If the article is not published after the upload succeeded, the uploaded S3 object is deleted on a best-effort basis and a delete failure is logged without masking the original error.
11. Duplicate `source_url`/slug checks run before generating and uploading the image, and are repeated immediately before insertion.
12. Historical articles keep their existing image URLs. Do not rewrite, migrate, or delete them.
13. Real photos. The `photo` provider may use a photo only if it shows the article's subject, or a stand-in for a story with nothing physical to show: the one clear leader of the company the story is about, the headquarters of the company, regulator or court it is about, or the software product on a device. A stand-in is found on Wikimedia Commons only. Every photo passes the vision check for the featured slot: the exact subject, a real photograph, no watermark, not text-heavy, not a marketing banner, not misleading, the subject prominent, not visibly dated, quality 8 or more. A photo of a real person is allowed; a generated likeness is not. A photo of a person is used only when the Commons file itself names that person. The photo is cropped to 16:9, stored in our bucket like any featured image, and credited on the article page with a link to its Commons page or the maker's page and, for Commons, its licence. A photo is never taken from a news source, and the same photo is not used as a featured image twice within 30 days.
    - A company leader can stand in only for that company's funding, leadership change, earnings, acquisition or lawsuit story.
    - Building and place photos must show the named site, and headquarters stand-ins must show the organisation's current main headquarters.
    - A fixed list in `internal/realphoto/headquarters.go` gives the current headquarters for listed organisations and overrides the planner.
    - For headquarters stand-ins with a listed move-in year, reject Commons photos with an unknown or earlier capture year before download.
    - Reject photos of buildings or places when people are the main subject or dominate the foreground.
    - Commons person photos require a capture year at most five years old in either slot, and other featured Commons photos with a known capture year may be at most ten years old.
    - A featured stand-in is skipped if the last seven days included a recorded featured subject of the same kind with the same subject or the same known maker.
    - Maker names also match when one is a leading whole-word prefix of the other after ignoring case and collapsing whitespace.
    - Record featured photos of the story's own person under the person's name, kind and maker for later stand-in checks only.
    - Research stories may use an exact-subject photo when photographable and never use stand-ins.

## Daily automation contract

This section, including the "one article per run" and "four slots a day" limits, applies only to the legacy Node importer while it remains the active publisher (see "Editorial queue (Go newsroom)" above). It does not describe or constrain the Go publisher.

- The external scheduler checks every five minutes in `Europe/Istanbul` and maintains four randomized publication slots per calendar day.
- Generate one slot in each window: 06:30 to 10:00, 10:30 to 14:00, 14:30 to 18:00, and 18:30 to 22:00.
- Target four successfully published articles per day, while publishing at most one new article per importer run.
- The repository entrypoint is `pnpm --filter @technews/server news:daily`.
- Run with `IMPORT_ONLY=1` and `MAX_IMPORTS=1`. The importer must clamp every individual run to one article even if a larger environment value is supplied.
- A slot is complete only when the database count increases by exactly one and the inserted row is identified. A run that publishes no compliant article must retry that slot after 30 minutes.
- An import-only run must not trigger bulk cleanup, rewriting or enhancement of older articles, or image backfills.
- Importer and scheduler locks must prevent overlapping runs.
- A rejected candidate is skipped. It must not be replaced with unverified or lower-quality material merely to fill a slot.
- Every candidate must pass the AI-only topic gate before fetching, rewriting, or insertion. The daily scheduler and manual importer must enforce the same boundary.
- A failed rewrite, failed validation, missing database field, or other unsafe state must make the run fail or skip the candidate. It must never silently publish fallback text.
- After insertion, verify the exact article through the public API and canonical public page. A verification warning does not permit a second insertion for the same slot.

The scheduler is external to this repository. Its operational status is a snapshot, not a guarantee. Verify the external scheduler, current daily state, and latest run directly whenever current status matters. Do not infer scheduler health from this repository alone.

## Manual publishing checklist

Before publishing manually:

1. Confirm the item is clearly AI-related, came from a current approved RSS feed, and is not a rejected item type. If an explicitly selected item has since aged out of the feed window, use only the bounded approved-aged-out path described above.
2. Confirm it is news, not a deal or promotion.
3. Check the canonical `source_url` and proposed slug for duplicates.
4. Verify every factual claim and quotation against the source.
5. Validate headline, excerpt, length, paragraph count, HTML tags, and prohibited language.
6. Confirm the author is `TechNews Editorial` and status is `published`.
7. Confirm `source` and `source_url` are populated and no source footer appears in the body.
8. Use the source `og:image` when usable, or generate a subject-matched fallback image.
9. Read the stored article back from the database or API and confirm all fields after insertion.

When these rules change, update this document and the matching importer validation in the same change.

# Market-gap note: point-in-time feature provenance checks

## Opportunity

The best-supported opening is **not** another general-purpose CSV validator or another basic train/test duplicate detector. Those categories already have tools. The narrower product hypothesis is a small local/CI gate that checks whether timestamp provenance columns in exported ML feature tables are consistent with the time a prediction would have been made.

A useful first check asks whether each source event was at or before the prediction timestamp, whether the source was actually available by then (accounting for ingestion delay), and optionally whether it falls inside a maximum lookback window. This is a concrete way to catch a class of temporal errors in teams that export their own training tables rather than producing them through a feature store. The prototype implements these checks in a dependency-free Go executable for CSV.

## Why the problem matters

Scikit-learn defines data leakage as using information that would not be available at prediction time; such leakage can make offline scores overly optimistic and hurt performance on new data [1].

Point-in-time joins are an established way to prevent this. Feast describes reconstructing feature state at each entity timestamp and scanning backward in time. Its documentation also makes an important distinction: event time alone may not be enough when values are backfilled or corrected later. Filtering on the created/availability timestamp is a separate option, which protects against using values that were not yet available at the historical prediction time [2]. Microsoft's ML documentation likewise describes source delay and temporal lookback as inputs to a leakage-safe historical join [3].

Public Kaamchor-Solutions ML projects provide relevant examples of the intended early-adopter workflow. FinSentinel documents point-in-time-correct transaction features and a time-based holdout [4]. The patient no-show predictor says features must reflect what was known at booking time and that a leakage guard is tested in the feature code [5]. These projects make the tool immediately applicable as an external preflight check if exported feature datasets include the corresponding provenance columns.

## What GitHub already offers

- **`jmweb-org/splitcheck`** is a direct competitor for row-overlap checks, but not for the specific provenance contract implemented here. Its README says it compares CSV, Parquet, JSON Lines, or text splits, reports exact and normalized-exact matches, and can fail CI at a configured overlap threshold [6]. This invalidates the simpler idea of building another generic train/test duplicate checker.
- **`cherylisabella/leakr`** is an R package that advertises train/test contamination, target leakage, temporal misalignment, and duplicate detection [7]. That is evidence the broader leakage category is not empty. Its package workflow is broader than a small post-export Go CSV gate, but that tool means `pitguard` should not claim it is the first tool to check temporal leakage.
- **Feast** performs point-in-time joins within a feature-store workflow [2]. Teams already using correct historical retrieval may not need a second guard. The narrower opportunity is for plain-CSV or non-feature-store pipelines that want a CI check over the exported artifact.
- General data validators and schema tools cover adjacent concerns, but schema correctness alone does not establish whether each feature value existed at prediction time.

## Competitive wedge and user hypothesis

The practical wedge is **small input surface + no service dependency + clear time contract + nonzero CI exit status**, rather than Go by itself. A single binary can be convenient for non-Python pipelines, but language choice alone is not evidence of customer demand. The first likely users are small ML teams and educational/reference projects that already produce CSV training tables and want to validate a timestamp contract outside a model-specific test suite.

A user would have to export provenance: at minimum a prediction timestamp and one or more source event-time columns; for backfills/late-arriving data, source availability/created-time columns as well. `pitguard` does not infer provenance from feature values, inspect feature-generation code, or guarantee that the supplied timestamps are accurate.

## Evidence strength and recommendation

**Evidence strength: moderate for a workflow niche; weak for market size, willingness to pay, or adoption.** The leakage failure mode is well established, the upstream systems expose concrete timestamp controls, and the organization has relevant public projects. Public repository descriptions establish product capabilities, not customer demand. The research did not find evidence that teams are actively seeking this exact Go CLI; absence in search results is not proof of absence.

Recommendation: treat this as an open-source validation experiment. Add provenance columns to a real feature export, run the tool in CI, and collect feedback from people building time-dependent tabular models. Before expanding to Parquet, automatic inference, or a hosted product, test whether teams are willing to maintain timestamp provenance in their data export and whether an external CLI catches issues beyond their existing tests or feature store.

## References

[1]: https://scikit-learn.org/stable/common_pitfalls.html#data-leakage "scikit-learn: Common pitfalls and recommended practices"
[2]: https://docs.feast.dev/getting-started/concepts/point-in-time-joins "Feast: Point-in-time joins"
[3]: https://learn.microsoft.com/en-us/azure/machine-learning/offline-retrieval-point-in-time-join-concepts?view=azureml-api-2 "Microsoft: Offline retrieval and point-in-time join concepts"
[4]: https://github.com/Kaamchor-Solutions/fin-sentinel "Kaamchor-Solutions: FinSentinel"
[5]: https://github.com/Kaamchor-Solutions/patient-noshow-predictor "Kaamchor-Solutions: Patient no-show predictor"
[6]: https://github.com/jmweb-org/splitcheck "jmweb-org: splitcheck"
[7]: https://github.com/cherylisabella/leakr "cherylisabella: leakr"

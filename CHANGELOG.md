# Changelog

beecs-ecotox is a port of the ecotoxicological submodels of BEEHAVE_ecotox to [beecs](https://github.com/mlange-42/beecs).
This changelog lists only the changes made in beecs-ecotox. Each release names the beecs version it is based on;
for changes to beecs itself, see the [beecs changelog](https://github.com/mlange-42/beecs/blob/main/CHANGELOG.md).

Version numbers follow beecs: a beecs-ecotox release has the same version as the beecs release it is based on.
Fixes to beecs-ecotox between beecs releases increase the patch version.
The Go module path is still `github.com/mlange-42/beecs`, so dependent modules use it through a `replace` directive, e.g.

```
replace github.com/mlange-42/beecs => github.com/fzeitner/beecs-ecotox v0.6.0
```

## [[v0.6.0]](https://github.com/mlange-42/beecs/compare/v0.6.0...fzeitner:beecs-ecotox:v0.6.0)

Based on beecs [v0.6.0](https://github.com/mlange-42/beecs/releases/tag/v0.6.0).

First release of beecs-ecotox: the port of the BEEHAVE_ecotox submodels for pesticide (PPP) exposure and effects, validated against the NetLogo model.

### Breaking changes

These also apply to the base beecs model (`model.Default`):

- The colony now dies when the honey stores are empty, as in BEEHAVE. This is done by `FixedTermination`
- `FixedTermination` now removes all bees when the colony dies. With `Termination.OnExtinction` set, the run also terminates
- `HoneyConsumption`: no honey is used for brood thermoregulation when there are no adult workers left

### Features

- Adds model `model.DefaultEtox`, and `model.WithSystemsEtox` for custom systems, to run simulations equivalent to BEEHAVE_ecotox
- Adds parameters `params.ParamsEtox` and `params.DefaultEtox()`, with `PPPApplication` (application, exposure and degradation, plus optional fixes to the NetLogo implementation) and `PPPToxicity` (oral and contact dose-response for foragers and larvae, nurse bee filter factors)
- Adds systems:
  - `InitEtox`: initializes the etox resources
  - `PPPApplication`: PPP exposure at flower patches
  - `ForagingEtox`: foraging with uptake of PPP into foragers and into the hive via contaminated nectar and pollen
  - `MortalityCohortsEtox`, `MortalityForagersEtox`: ETOX mortality of cohorts and foragers
  - `EtoxStorages`: in-hive exposure, the fate of PPP, and the honey store compartments, kept in sync with the beecs honey store
- Adds forager components `comp.EtoxLoad` and `comp.PPPExpo`, patch components `comp.PatchPropertiesEtox` and `comp.ResourceEtox`, and globals for etox cohorts, stores and statistics (`InHiveEtox`, `LarvaeEtox`, `StoragesEtox`, `PPPFate`, `PopulationStatsEtox`)
- Adds BEEHAVE's winter extinction criterion. At the end of each year, the colony dies if it has fewer adult workers than the critical colony size. This is set by the new parameters `Termination.WinterCritExtinction` (default `false`) and `Termination.CritColonySizeWinter` (default `4000`)
- Adds observer `DebugEtox` for etox doses and stores
- Adds the embedded foraging period file `foraging-period/rothamsted2009.txt`
- Adds `ConsumptionStats.PollenDaily`, the daily pollen consumption

### Tests

- Adds the test folder `_tests/defaultEtox` with a comparison against BEEHAVE_ecotox. It includes the NetLogo model used for the comparison, the output of both models and the plots of the comparison
- Adapts the Python scripts in `_tests/py` for the ecotox comparison

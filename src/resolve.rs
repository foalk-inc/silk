//! Dependency resolution and the lockfile, without any I/O here.
//!
//! stdin:  {"reqs": [..], "packuments": {name: packument},
//!          "lock": "<js.lock content>" | null, "frozen": bool,
//!          "publishedBefore": "<RFC 3339>" | null}
//! stdout: {"missing": [name]}                        fetch these and call again
//!         {"packages": [..], "lock": "<content>"}    done

use std::cell::RefCell;
use std::collections::{BTreeMap, BTreeSet, HashMap};
use std::sync::Arc;

use chrono::{DateTime, Utc};
use deno_lockfile::{
    Lockfile, LockfileContent, NpmPackageDependencyLockfileInfo, NpmPackageLockfileInfo,
};
use deno_npm::registry::{NpmPackageInfo, NpmRegistryApi, NpmRegistryPackageInfoLoadError};
use deno_npm::resolution::{
    AddPkgReqsOptions, NewestDependencyDateOptions, NpmRegistryDefaultTarballUrlProvider,
    NpmResolutionSnapshot, NpmVersionResolver, SnapshotFromLockfileParams, snapshot_from_lockfile,
};
use deno_npm::{NpmPackageId, NpmResolutionPackage};
use deno_semver::jsr::JsrDepPackageReq;
use deno_semver::package::PackageReq;
use serde::Deserialize;
use serde_json::{Value, json};

#[derive(Deserialize)]
#[serde(rename_all = "camelCase")]
struct Request {
    reqs: Vec<String>,
    packuments: BTreeMap<String, Arc<NpmPackageInfo>>,
    lock: Option<String>,
    /// The lock must already match `reqs`; nothing is resolved.
    #[serde(default)]
    frozen: bool,
    published_before: Option<DateTime<Utc>>,
}

struct Registry {
    packuments: BTreeMap<String, Arc<NpmPackageInfo>>,
    missing: RefCell<BTreeSet<String>>,
}

#[async_trait::async_trait(?Send)]
impl NpmRegistryApi for Registry {
    async fn package_info(
        &self,
        name: &str,
    ) -> Result<Arc<NpmPackageInfo>, NpmRegistryPackageInfoLoadError> {
        self.packuments.get(name).cloned().ok_or_else(|| {
            self.missing.borrow_mut().insert(name.to_string());
            NpmRegistryPackageInfoLoadError::PackageNotExists {
                package_name: name.to_string(),
            }
        })
    }
}

/// Loads the locked graph, keeping only the entries package.json still asks for.
/// With `frozen`, any difference between the two is an error instead.
fn load_lock(
    content: &str,
    reqs: &[PackageReq],
    frozen: bool,
) -> Result<NpmResolutionSnapshot, String> {
    let value: Value = serde_json::from_str(content).map_err(|e| format!("js.lock: {e}"))?;
    if value["version"] != "5" {
        return Err(format!("js.lock: unsupported version {}", value["version"]));
    }
    let mut content = LockfileContent::from_json(value).map_err(|e| format!("js.lock: {e}"))?;
    if frozen {
        let locked: BTreeSet<String> = content
            .packages
            .specifiers
            .keys()
            .map(|k| k.req.to_string())
            .collect();
        let wanted: BTreeSet<String> = reqs.iter().map(|r| r.to_string()).collect();
        if locked != wanted {
            let added: Vec<_> = wanted.difference(&locked).collect();
            let removed: Vec<_> = locked.difference(&wanted).collect();
            return Err(format!(
                "js.lock does not match package.json (not locked: {added:?}, no longer declared: {removed:?}); run install"
            ));
        }
    }
    content.packages.specifiers.retain(|k, _| reqs.contains(&k.req));
    let lockfile = Lockfile {
        overwrite: false,
        has_content_changed: false,
        content,
        filename: "js.lock".into(),
    };
    let snapshot = snapshot_from_lockfile(SnapshotFromLockfileParams {
        link_packages: &HashMap::new(),
        lockfile: &lockfile,
        default_tarball_url: &NpmRegistryDefaultTarballUrlProvider,
        dedup_equivalent_peer_variants: true,
    })
    .map_err(|e| format!("js.lock: {e}"))?;
    Ok(NpmResolutionSnapshot::new(snapshot))
}

/// The packages reachable from the requirements; drops what was removed.
fn reachable<'a>(
    snapshot: &'a NpmResolutionSnapshot,
    reqs: &[PackageReq],
) -> Result<BTreeMap<String, &'a NpmResolutionPackage>, String> {
    let mut queue: Vec<NpmPackageId> = Vec::new();
    for req in reqs {
        let package = snapshot
            .resolve_pkg_from_pkg_req(req)
            .map_err(|e| e.to_string())?;
        queue.push(package.id.clone());
    }
    let mut found = BTreeMap::new();
    while let Some(id) = queue.pop() {
        let package = snapshot
            .package_from_id(&id)
            .ok_or_else(|| format!("{} is not in the graph", id.as_serialized()))?;
        if found.insert(id.as_serialized().to_string(), package).is_none() {
            queue.extend(package.dependencies.values().cloned());
        }
    }
    Ok(found)
}

fn write_lock(
    snapshot: &NpmResolutionSnapshot,
    reqs: &[PackageReq],
    packages: &BTreeMap<String, &NpmResolutionPackage>,
) -> Result<String, String> {
    let mut lockfile = Lockfile::new_empty("js.lock".into(), false);
    for req in reqs {
        let id = snapshot
            .resolve_pkg_from_pkg_req(req)
            .map_err(|e| e.to_string())?
            .id
            .as_serialized()
            .to_string();
        // The specifier value is the id without the leading "name@".
        let value = &id[req.name.len() + 1..];
        lockfile.insert_package_specifier(JsrDepPackageReq::npm(req.clone()), value.into());
    }
    for (id, package) in packages {
        let (mut dependencies, mut optional) = (Vec::new(), Vec::new());
        for (name, dep) in &package.dependencies {
            let info = NpmPackageDependencyLockfileInfo {
                name: name.clone(),
                id: dep.as_serialized(),
            };
            if package.optional_dependencies.contains(name) {
                optional.push(info);
            } else {
                dependencies.push(info);
            }
        }
        let optional_peers = optional_peer_infos(package);
        let dist = serde_json::to_value(&package.dist).map_err(|e| e.to_string())?;
        lockfile.insert_npm_package(NpmPackageLockfileInfo {
            serialized_id: id.as_str().into(),
            integrity: dist["integrity"].as_str().map(str::to_string),
            dependencies,
            optional_dependencies: optional,
            optional_peers,
            os: package.system.os.clone(),
            cpu: package.system.cpu.clone(),
            tarball: None, // spike: the default registry only
            deprecated: package.is_deprecated,
            scripts: package.has_scripts,
            bin: package.has_bin,
        });
    }
    Ok(lockfile.as_json_string())
}

fn optional_peer_infos(package: &NpmResolutionPackage) -> Vec<NpmPackageDependencyLockfileInfo> {
    package
        .optional_peer_dependencies
        .iter()
        .filter_map(|name| {
            Some(NpmPackageDependencyLockfileInfo {
                name: name.clone(),
                id: package.dependencies.get(name)?.as_serialized(),
            })
        })
        .collect()
}

pub fn resolve(input: &str) -> Result<String, String> {
    let request: Request = serde_json::from_str(input).map_err(|e| e.to_string())?;
    let reqs = request
        .reqs
        .iter()
        // js.lock stores normalized requirements ("^4" becomes "4"), so compare
        // and look up in that form.
        .map(|r| {
            let req = PackageReq::from_str(r).map_err(|e| e.to_string())?;
            PackageReq::from_str(&req.to_string_normalized()).map_err(|e| e.to_string())
        })
        .collect::<Result<Vec<_>, _>>()?;

    let mut snapshot = match &request.lock {
        Some(content) => load_lock(content, &reqs, request.frozen)?,
        None if request.frozen => return Err("js.lock is missing; run install".into()),
        None => NpmResolutionSnapshot::new(Default::default()),
    };

    // Only ask the registry when the lock does not already answer everything.
    if !reqs.iter().all(|r| snapshot.package_reqs().contains_key(r)) {
        let registry = Registry {
            packuments: request.packuments,
            missing: Default::default(),
        };
        let mut version_resolver = NpmVersionResolver::default();
        if let Some(date) = request.published_before {
            version_resolver.newest_dependency_date_options =
                NewestDependencyDateOptions::from_date(date);
        }
        let result = futures::executor::block_on(snapshot.add_pkg_reqs(
            &registry,
            AddPkgReqsOptions {
                package_reqs: &reqs,
                version_resolver: &version_resolver,
                should_dedup: true,
            },
            None,
        ));
        // A missing packument surfaces as a resolution error, so check it first.
        let missing = registry.missing.take();
        if !missing.is_empty() {
            return Ok(json!({ "missing": missing }).to_string());
        }
        snapshot = result.dep_graph_result.map_err(|e| e.to_string())?;
    }

    let found = reachable(&snapshot, &reqs)?;
    let lock = write_lock(&snapshot, &reqs, &found)?;
    let packages: Vec<Value> = found
        .iter()
        .map(|(id, p)| {
            json!({
                "id": id,
                "name": p.id.nv.name.to_string(),
                "version": p.id.nv.version.to_string(),
                "dist": p.dist,
            })
        })
        .collect();
    Ok(json!({ "packages": packages, "lock": lock }).to_string())
}

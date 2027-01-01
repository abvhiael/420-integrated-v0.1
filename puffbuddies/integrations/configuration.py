"""Configuration loader for server-side PB-R03 integration composition."""
from __future__ import annotations
from pathlib import Path
from .native_transport import ProviderOrigin, NativeTransport, strict_object
from .chain_reader import ChainConfiguration, ChainReader, ContractPin, ServicePin
from .public_providers import PublicProviders
from .composition import PrivateOwnerPorts, ProviderComposition
import time
from .private_providers import configured_ports


def _shape(value, keys):
    if not isinstance(value, dict) or set(value) != set(keys):
        raise ValueError("invalid provider configuration fields")
    return value


def _pin(row):
    return ContractPin(**_shape(row, ("address","runtime_sha256","code_hash")))


def compose(config: dict, *, private: PrivateOwnerPorts | None = None,
            clock=time.time, allow_test_loopback=False, private_bindings=None,
            private_credentials=None, verifier_version=None, proof_scheme=None):
    """Build actual native transports from trusted operator configuration.

    The default is TLS only; test loopback is an explicit caller-only option,
    never a file or environment-controlled production switch. Missing owner
    adapters remain unconfigured, not permissive defaults.
    """
    if type(allow_test_loopback) is not bool:
        raise ValueError("test mode must be explicit")
    if not isinstance(config, dict):
        raise ValueError("invalid provider configuration")
    oracle_config = config.get("subscription_oracle")
    row = _shape({k:v for k,v in config.items() if k != "subscription_oracle"}, ("schema","chain_id","genesis_hash","private_rpc_origin",
                          "registry","services","components","public_origins",
                          "approved_analytics_metrics"))
    if row["schema"] != "puffbuddies-provider-composition-v1":
        raise ValueError("unsupported provider configuration schema")
    services = row["services"]
    components = row["components"]
    origins = row["public_origins"]
    metrics = row["approved_analytics_metrics"]
    if (not all(isinstance(v,dict) for v in (services,components,origins))
            or not isinstance(metrics,list) or len(metrics)>64):
        raise ValueError("provider mapping configuration required")
    if len(set(metrics)) != len(metrics):
        raise ValueError("duplicate approved metric")
    bindings = {}
    for name, item in services.items():
        v = _shape(item, ("revision","contract"))
        bindings[name] = ServicePin(v["revision"],_pin(v["contract"]))
    chain = ChainReader(ChainConfiguration(row["chain_id"],row["genesis_hash"],
        _pin(row["registry"]),bindings,{k:_pin(v) for k,v in components.items()}),
        NativeTransport(ProviderOrigin(row["private_rpc_origin"],allow_test_loopback)),
        clock=clock)
    public = PublicProviders(chain, {
        name:NativeTransport(ProviderOrigin(origin,allow_test_loopback))
        for name,origin in origins.items()
    },approved_metrics=metrics,clock=clock)
    if private_bindings is not None:
        if private is not None or private_credentials is None:
            raise ValueError("one explicit private provider composition required")
        private=configured_ports(private_bindings,private_credentials,chain_id=chain.config.chain_id,
            revisions={name:pin.revision for name,pin in bindings.items()},
            verifier_version=verifier_version,proof_scheme=proof_scheme,clock=clock,
            allow_test_loopback=allow_test_loopback)
    elif private_credentials is not None:
        raise ValueError("private credentials require explicit owner bindings")
    oracle = None
    if "subscription_oracle" in config:
        from .subscription_oracle import SubscriptionOracle
        o = _shape(oracle_config, ("feed_id","revision","contract"))
        oracle = SubscriptionOracle(chain, ServicePin(o["revision"], _pin(o["contract"])), o["feed_id"])
    return ProviderComposition(chain,public,private or PrivateOwnerPorts(),clock,oracle)


def load_configuration(path: str | Path, *, private=None, clock=time.time,
                       private_bindings=None, private_credentials=None,
                       verifier_version=None, proof_scheme=None):
    # Server-only configuration. No file path from a browser or request body.
    with Path(path).open("rb") as f:
        raw=f.read(65537)
    if len(raw)>65536:
        raise ValueError("provider configuration too large")
    return compose(strict_object(raw),private=private,clock=clock,
        private_bindings=private_bindings,private_credentials=private_credentials,
        verifier_version=verifier_version,proof_scheme=proof_scheme)

// Platform base policies (sb-policy(5)). Default deny; forbid beats permit.

// Reads are scoped to the principal's tenant. The source's live ACL must also allow (ADR-0002).
permit (principal, action == Action::"read", resource is Chunk)
when { principal.tenant == resource.tenant };

permit (principal, action == Action::"read", resource is Document)
when { principal.tenant == resource.tenant };

// Everyone in a tenant may use their own cell's ask agent.
permit (principal, action == Action::"use_agent", resource == Agent::"ask")
when { principal.tenant == resource.tenant };

// draft-reply, where the tenant's manifest enables it (SB-409); tenant policies may narrow
// it further (by group or by ticket project). It drafts only: a person always sends.
permit (principal, action == Action::"use_agent", resource == Agent::"draft-reply")
when { principal.tenant == resource.tenant && resource has enabled && resource.enabled };

// Department agents (SB-1102), where the manifest enables them: read-only, and the cell
// runs each only in a space of its own template (sb-agents(7), Department agents). update
// (SB-4102) runs only in a space with updates: true, and leader-week (SB-4503) only in a space
// with teams and its leader's week on.
permit (principal, action == Action::"use_agent", resource is Agent)
when {
  principal.tenant == resource.tenant && resource has enabled && resource.enabled && !resource.consequential &&
  (resource.name == "incident-summary" || resource.name == "spec-digest" || resource.name == "close-checklist" || resource.name == "runbook-answer" ||
   resource.name == "policy-answer" || resource.name == "clause-finder" || resource.name == "account-brief" || resource.name == "case-brief" ||
   resource.name == "brand-check" || resource.name == "sop-steps" || resource.name == "design-rationale" || resource.name == "exec-brief" ||
   resource.name == "update" || resource.name == "leader-week")
};

// The legwork agents (SB-4201, SB-4202, SB-4204 to SB-4207, SB-4506, SB-4604): read-only, of no template, in any space or
// company-wide; tenant policies may narrow them by group or space.
permit (principal, action == Action::"use_agent", resource is Agent)
when {
  principal.tenant == resource.tenant && resource has enabled && resource.enabled && !resource.consequential &&
  (resource.name == "research" || resource.name == "meeting-prep" || resource.name == "incident-brief" || resource.name == "voc" ||
   resource.name == "fix-draft" || resource.name == "goal-check-in" || resource.name == "catch-up" ||
   resource.name == "incident-review" || resource.name == "procedure-step")
};

// The heads (SB-7302): read-only like a department agent, each only in a space of its own
// template, and only as its role's one holder who let it (LAW-37); tenant policies may narrow
// them by group or space.
permit (principal, action == Action::"use_agent", resource is Agent)
when {
  principal.tenant == resource.tenant && resource has enabled && resource.enabled && !resource.consequential &&
  (resource.name == "head-engineering" || resource.name == "head-product" || resource.name == "head-design" || resource.name == "head-sales" ||
   resource.name == "head-marketing" || resource.name == "head-support" || resource.name == "head-people" || resource.name == "head-finance" ||
   resource.name == "head-legal" || resource.name == "head-it-security" || resource.name == "head-operations" || resource.name == "head-executive")
};

// The job agents (SB-7501): read-only like a head, each only in a space of its own template
// (the generic job agent in any department's space), only as the person it stands in for
// (LAW-37) and only once hired (SB-7504); tenant policies may narrow them by group or space.
permit (principal, action == Action::"use_agent", resource is Agent)
when {
  principal.tenant == resource.tenant && resource has enabled && resource.enabled && !resource.consequential &&
  (resource.name like "job-*" || resource.name == "job")
};

// Stewards (SB-1201): a member of one of a space's stewards groups may propose a change to
// that space; the kernel puts the asker's groups, as group:NAME, in context.groups.
permit (principal, action == Action::"propose_space", resource is SpaceConfig)
when { principal.tenant == resource.tenant && context has groups && resource.stewards.containsAny(context.groups) };

// Stewards run their space's quarterly access review (SB-1202).
permit (principal, action == Action::"review_space", resource is SpaceConfig)
when { principal.tenant == resource.tenant && context has groups && resource.stewards.containsAny(context.groups) };

// Stewards answer their space's questions; questions_to answers company-wide ones (SB-1704).
permit (principal, action == Action::"answer_questions", resource is SpaceConfig)
when { principal.tenant == resource.tenant && context has groups && resource.stewards.containsAny(context.groups) };

// A handover brief of a person is for the person, their manager, or a steward of one of
// their spaces (SB-1707); the cell puts those relations in context.relations.
permit (principal, action == Action::"brief_handover", resource is User)
when { principal.tenant == resource.tenant && context has relations && context.relations.containsAny(["self", "manager", "steward"]) };

// A note is published only by a steward of its space (SB-1705): the cell passes the space's
// stewards and the caller's groups; a call without them is refused.
forbid (principal, action == Action::"call_tool", resource is Tool)
when { resource.name == "note-publish" }
unless { context has stewards && context has groups && context.stewards.containsAny(context.groups) };

// Legal stewards place and release legal holds (SB-1207).
permit (principal, action in [Action::"place_hold", Action::"release_hold"], resource is LegalHold)
when { principal.tenant == resource.tenant && context has groups && resource.stewards.containsAny(context.groups) };

// Operators approve stewards' proposals, never their own (LAW-15).
permit (principal in Group::"sb-operators", action == Action::"approve_space", resource is SpaceProposal)
when { principal.tenant == resource.tenant };

forbid (principal, action == Action::"approve_space", resource is SpaceProposal)
when { resource.requester == principal };

// Nobody approves their own action (LAW-15).
forbid (principal, action == Action::"approve", resource is ProposedAction)
when { resource.requester == principal };

// Whatever a tenant's own policies permit, only the group named for this approval (the
// workflow's, or a duty's for the second) approves it (SB-1204, sb-approvals(7)).
forbid (principal, action == Action::"approve", resource is ProposedAction)
unless { principal in resource.approvers };

// Never approve across tenants (LAW-02).
forbid (principal, action == Action::"approve", resource is ProposedAction)
unless { principal.tenant == resource.tenant };

// Admin only on your own cell.
forbid (principal, action == Action::"admin", resource is Cell)
unless { principal.tenant == resource.tenant };

// Tools from the release's registry (SB-405): any user of the tenant may call a tool that
// isn't consequential; the tool bus still checks kill switches and audits first.
permit (principal, action == Action::"call_tool", resource is Tool)
when { principal.tenant == resource.tenant && !resource.consequential };

// Proposing an action for the tenant's enabled workflow (SB-406). It only drafts: running
// it needs an approval by someone else in the workflow's approver group.
permit (principal, action == Action::"propose", resource is Workflow)
when { principal.tenant == resource.tenant };

// Approvers are the workflow's approver group (sb-approvals(7)); the forbids above still
// stop self-approval and approval across tenants.
permit (principal, action == Action::"approve", resource is ProposedAction)
when { principal.tenant == resource.tenant && principal in resource.approvers };

// The operator role (SB-603): members of the tenant's own sb-operators group administer
// their own cell. Groups come from the cell's directory, so this never reaches another
// tenant; the forbid above is the second guard.
permit (principal in Group::"sb-operators", action == Action::"admin", resource is Cell)
when { principal.tenant == resource.tenant };


// Factory operators (SB-702): the sb-factory-operators group of the factory's own tenant,
// on custody records the factory holds. Custody records always carry the factory's tenant;
// the kernel never fills it in for them.
permit (
  principal in Group::"sb-factory-operators",
  action in [Action::"view_custody", Action::"plan_handoff", Action::"approve_handoff", Action::"execute_handoff", Action::"abort_handoff"],
  resource is CellCustody
)
when { principal.tenant == resource.tenant };

// Tenant owners (SB-702): the sb-owners group of the tenant's own IdP, on their own cell.
permit (
  principal in Group::"sb-owners",
  action in [Action::"view_custody", Action::"approve_handoff", Action::"detach"],
  resource is Cell
)
when { principal.tenant == resource.tenant };

// Nobody approves their own hand-off plan: the factory side needs a second operator.
forbid (principal, action == Action::"approve_handoff", resource)
when { context has planner && context.planner == principal };

// Neither role reads content outside its own tenant (LAW-02); they add no read permit.
forbid (principal in Group::"sb-factory-operators", action == Action::"read", resource)
unless { principal.tenant == resource.tenant };

forbid (principal in Group::"sb-owners", action == Action::"read", resource)
unless { principal.tenant == resource.tenant };

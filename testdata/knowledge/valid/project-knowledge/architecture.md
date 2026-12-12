# Architecture

This page shows how the parts of the fixture project fit together.

## Context

Users log in, then export invoices.

## Layers

The domain layer holds billing. The service layer holds auth.

## Invariants

Billing never imports auth.

## Data flow

A request goes to auth first, then to billing.

## External dependencies

None.

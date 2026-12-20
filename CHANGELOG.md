# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [v0.1.0] - 2026-12-20

### Added

- Initial release: 53 architecture and security rules in six presets, run as a Go test
  - `laravel.Essentials()` (14 rules): Every Laravel Go application, with the conventions of the docs
  - `laravel.Security()` (10 rules): Just the security rules of a Laravel Go application
  - `laravel.Strict()` (44 rules): Laravel Go applications with strict conventions (recommended)
  - `laravel.ActionPattern()` (8 rules): Laravel Go applications that use the action pattern
  - `tenken.Security()` (3 rules): Just the security rules of any Go application
  - `tenken.Strict()` (7 rules): Any Go application with strict conventions
  - A fluent custom rule builder to create any rule you can imagine


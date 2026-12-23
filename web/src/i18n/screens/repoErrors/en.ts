// SCREEN catalogue part "repoErrors" (23 December 2026): the refusals of the
// managed package repositories (err.REPO_*), moved out of "errors" as one
// group, because its Turkish file had filled that part. No budget is raised.
//
// "repoErrors" ekran parçası: yönetilen paket depolarının retleri; dolan
// "errors" parçasından bütün bir küme olarak ayrıldı.

export const enRepoErrorsScreens = {
    'err.REPO_STATUS_UNAVAILABLE': 'Repository status could not be checked because the server agent is unavailable. Try again.',
    'err.REPO_PACKAGES_UNAVAILABLE': 'The repository is enabled, but its package list could not be loaded. The distribution default remains available when the repository is optional.',
    'err.REPO_AGENT_UNAVAILABLE': 'The server agent could not complete the repository operation. Try again and check the audit log if it persists.',
    'err.REPO_INVALID_REQUEST': 'The repository request is invalid.',
    'err.REPO_UNSUPPORTED_SYSTEM': 'Managed repositories are not supported on this operating system.',
    'err.REPO_UNSUPPORTED_DISTRIBUTION': 'This managed repository is not available for the detected distribution or release.',
    'err.REPO_KEY_UNTRUSTED': 'The repository signing key did not match the pinned publisher fingerprint. Nothing was changed.',
    'err.REPO_ENABLE_FAILED': 'The repository could not be enabled. The previous source and key were preserved.',
    'err.REPO_DISABLE_FAILED': 'The repository could not be disabled.',
    'err.REPO_CONFIGURATION_INVALID': 'The repository configuration has drifted. Use Enable/Repair to validate and publish the trusted recipe again.',
    'err.REPO_STATUS_FAILED': 'The repository configuration could not be verified.',
    'err.REPO_PACKAGES_FAILED': 'The repository package list could not be read.',
} as const;

export type RepoErrorsScreenKey = keyof typeof enRepoErrorsScreens;

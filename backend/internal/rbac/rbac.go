package rbac

import (
	"context"
	"fmt"
	"log/slog"

	authv1 "k8s.io/api/authorization/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

// CanI checks if a user (identified by groups/username) can perform a verb on a resource.
func CanI(ctx context.Context, clientset kubernetes.Interface, username string, groups []string, verb, resource, namespace, apiGroup string) (bool, error) {
	extra := make(map[string]authv1.ExtraValue)
	review := &authv1.SubjectAccessReview{
		Spec: authv1.SubjectAccessReviewSpec{
			User:   username,
			Groups: groups,
			Extra:  extra,
			ResourceAttributes: &authv1.ResourceAttributes{
				Namespace: namespace,
				Verb:      verb,
				Group:     apiGroup,
				Resource:  resource,
			},
		},
	}

	result, err := clientset.AuthorizationV1().SubjectAccessReviews().Create(ctx, review, metav1.CreateOptions{})
	if err != nil {
		return false, fmt.Errorf("SubjectAccessReview failed: %w", err)
	}

	slog.Debug("RBAC check",
		"user", username,
		"verb", verb,
		"resource", resource,
		"namespace", namespace,
		"allowed", result.Status.Allowed,
	)

	return result.Status.Allowed, nil
}

// CanIForUser is a convenience helper that accepts a username and groups slice.
func CanIForUser(ctx context.Context, clientset kubernetes.Interface, username string, groups []string, verb, resource, namespace, apiGroup string) (bool, error) {
	return CanI(ctx, clientset, username, groups, verb, resource, namespace, apiGroup)
}

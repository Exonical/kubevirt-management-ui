package rbac

import (
	"context"
	"testing"

	authv1 "k8s.io/api/authorization/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/kubernetes/fake"
	k8stesting "k8s.io/client-go/testing"
)

func TestCanI_Allowed(t *testing.T) {
	client := fake.NewSimpleClientset()
	client.PrependReactor("create", "subjectaccessreviews", func(action k8stesting.Action) (bool, runtime.Object, error) {
		return true, &authv1.SubjectAccessReview{
			Status: authv1.SubjectAccessReviewStatus{
				Allowed: true,
			},
		}, nil
	})

	allowed, err := CanI(context.Background(), client, "testuser", []string{"developers"}, "get", "virtualmachines", "default", "kubevirt.io")
	if err != nil {
		t.Fatal(err)
	}
	if !allowed {
		t.Error("expected allowed=true")
	}
}

func TestCanI_Denied(t *testing.T) {
	client := fake.NewSimpleClientset()
	client.PrependReactor("create", "subjectaccessreviews", func(action k8stesting.Action) (bool, runtime.Object, error) {
		return true, &authv1.SubjectAccessReview{
			Status: authv1.SubjectAccessReviewStatus{
				Allowed: false,
				Reason:  "no binding found",
			},
		}, nil
	})

	allowed, err := CanI(context.Background(), client, "testuser", []string{"viewers"}, "delete", "virtualmachines", "production", "kubevirt.io")
	if err != nil {
		t.Fatal(err)
	}
	if allowed {
		t.Error("expected allowed=false")
	}
}

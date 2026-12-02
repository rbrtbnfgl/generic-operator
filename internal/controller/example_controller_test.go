package controller

import (
	"context"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	v1alpha1 "github.com/rbrtbnfgl/example-operator/api/v1alpha1"
)

func TestReconcileCreatesDeployment(t *testing.T) {
	scheme := runtime.NewScheme()
	_ = clientgoscheme.AddToScheme(scheme)
	_ = v1alpha1.AddToScheme(scheme)

	ex := &v1alpha1.Example{
		ObjectMeta: metav1.ObjectMeta{Name: "demo", Namespace: "default"},
		Spec:       v1alpha1.ExampleSpec{Replicas: 2, Image: "nginx:1.27"},
	}
	c := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(ex).WithStatusSubresource(ex).Build()
	r := &ExampleReconciler{Client: c, Scheme: scheme}

	key := types.NamespacedName{Name: "demo", Namespace: "default"}
	if _, err := r.Reconcile(context.Background(), ctrl.Request{NamespacedName: key}); err != nil {
		t.Fatalf("reconcile: %v", err)
	}

	var dep appsv1.Deployment
	if err := c.Get(context.Background(), key, &dep); err != nil {
		t.Fatalf("expected deployment: %v", err)
	}
	if *dep.Spec.Replicas != 2 {
		t.Errorf("replicas = %d, want 2", *dep.Spec.Replicas)
	}
}

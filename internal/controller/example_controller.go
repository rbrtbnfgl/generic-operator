package controller

import (
	"context"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	logf "sigs.k8s.io/controller-runtime/pkg/log"

	appsexamplev1alpha1 "github.com/rbrtbnfgl/example-operator/api/v1alpha1"
)

// ExampleReconciler reconciles an Example object.
type ExampleReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=apps.example.com,resources=examples,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=apps.example.com,resources=examples/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=apps.example.com,resources=examples/finalizers,verbs=update
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=coordination.k8s.io,resources=leases,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=events,verbs=create;patch

// Reconcile moves the cluster toward the state described by an Example.
func (r *ExampleReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx)

	var ex appsexamplev1alpha1.Example
	if err := r.Get(ctx, req.NamespacedName, &ex); err != nil {
		// Deleted: owned objects are garbage-collected via ownerReferences.
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	// Ensure the Deployment exists and matches the spec.
	dep := &appsv1.Deployment{ObjectMeta: metav1.ObjectMeta{Name: ex.Name, Namespace: ex.Namespace}}
	op, err := controllerutil.CreateOrUpdate(ctx, r.Client, dep, func() error {
		labels := map[string]string{"app.kubernetes.io/name": ex.Name}
		dep.Spec.Replicas = ptr.To(ex.Spec.Replicas)
		dep.Spec.Selector = &metav1.LabelSelector{MatchLabels: labels}
		dep.Spec.Template.Labels = labels
		if len(dep.Spec.Template.Spec.Containers) == 0 {
			dep.Spec.Template.Spec.Containers = []corev1.Container{{Name: "app"}}
		}
		dep.Spec.Template.Spec.Containers[0].Image = ex.Spec.Image
		return controllerutil.SetControllerReference(&ex, dep, r.Scheme)
	})
	if err != nil {
		return ctrl.Result{}, err
	}
	if op != controllerutil.OperationResultNone {
		log.Info("Deployment reconciled", "operation", op)
	}

	// Reflect observed state back into status.
	ex.Status.ReadyReplicas = dep.Status.ReadyReplicas
	cond := metav1.Condition{
		Type:               "Available",
		Status:             metav1.ConditionFalse,
		Reason:             "ReplicasNotReady",
		ObservedGeneration: ex.Generation,
	}
	if dep.Status.ReadyReplicas == ex.Spec.Replicas {
		cond.Status, cond.Reason = metav1.ConditionTrue, "AllReplicasReady"
	}
	meta.SetStatusCondition(&ex.Status.Conditions, cond)

	if err := r.Status().Update(ctx, &ex); err != nil {
		return ctrl.Result{}, err
	}
	return ctrl.Result{}, nil
}

// SetupWithManager registers the controller with the manager.
func (r *ExampleReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&appsexamplev1alpha1.Example{}).
		Owns(&appsv1.Deployment{}).
		Complete(r)
}

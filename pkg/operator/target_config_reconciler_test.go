package operator

import (
	"context"
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	fakediscovery "k8s.io/client-go/discovery/fake"
	"k8s.io/client-go/kubernetes/fake"
	"k8s.io/utils/clock"

	"github.com/openshift/jobset-operator/pkg/operator/operatorclient"
	"github.com/openshift/library-go/pkg/operator/events"
	"github.com/openshift/library-go/pkg/operator/resource/resourceapply"
)

func TestManageNetworkPolicyOperandAllow(t *testing.T) {
	ctx := context.Background()
	kubeClient := fake.NewSimpleClientset()
	recorder := events.NewInMemoryRecorder("test", clock.RealClock{})
	testNamespace := "test-namespace"

	reconciler := &TargetConfigReconciler{
		kubeClient:        kubeClient,
		eventRecorder:     recorder,
		operatorNamespace: testNamespace,
		resourceCache:     resourceapply.NewResourceCache(),
	}

	ownerReference := metav1.OwnerReference{
		APIVersion: "operator.openshift.io/v1",
		Kind:       "JobSetOperator",
		Name:       operatorclient.OperatorConfigName,
		UID:        "test-uid",
	}

	netpol, modified, err := reconciler.manageNetworkPolicyOperandAllow(ctx, ownerReference)
	if err != nil {
		t.Fatalf("failed to apply network policy: %v", err)
	}
	if !modified {
		t.Fatal("expected modified=true on first apply")
	}
	if netpol.Name != "jobset-operand" {
		t.Errorf("expected name %q, got %q", "jobset-operand", netpol.Name)
	}
	if netpol.Namespace != testNamespace {
		t.Errorf("expected namespace %q, got %q", testNamespace, netpol.Namespace)
	}

	t.Run("second apply is idempotent", func(t *testing.T) {
		_, modified, err := reconciler.manageNetworkPolicyOperandAllow(ctx, ownerReference)
		if err != nil {
			t.Fatalf("second apply should not error, got: %v", err)
		}
		if modified {
			t.Error("expected modified=false on second apply (no changes)")
		}
	})
}

func TestIsResourceRegisteredServiceMonitor(t *testing.T) {
	serviceMonitorGVK := schema.GroupVersionKind{
		Group:   "monitoring.coreos.com",
		Version: "v1",
		Kind:    "ServiceMonitor",
	}

	t.Run("not registered on cluster without prometheus operator", func(t *testing.T) {
		kubeClient := fake.NewSimpleClientset()
		found, err := isResourceRegistered(kubeClient.Discovery(), serviceMonitorGVK)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if found {
			t.Error("expected ServiceMonitor not to be registered")
		}
	})

	t.Run("registered when monitoring.coreos.com/v1 ServiceMonitor exists", func(t *testing.T) {
		kubeClient := fake.NewSimpleClientset()
		fakeDiscovery := kubeClient.Discovery().(*fakediscovery.FakeDiscovery)
		fakeDiscovery.Resources = []*metav1.APIResourceList{
			{
				GroupVersion: "monitoring.coreos.com/v1",
				APIResources: []metav1.APIResource{
					{Name: "servicemonitors", Kind: "ServiceMonitor"},
				},
			},
		}
		found, err := isResourceRegistered(kubeClient.Discovery(), serviceMonitorGVK)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !found {
			t.Error("expected ServiceMonitor to be registered")
		}
	})
}

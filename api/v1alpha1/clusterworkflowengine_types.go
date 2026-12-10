// Copyright 2026 The OpenChoreo Authors
// SPDX-License-Identifier: Apache-2.0

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// ClusterWorkflowEngineAdapter identifies the workflow engine adapter route.
type ClusterWorkflowEngineAdapter struct {
	// Target is the route name configured on the cluster agent for this adapter.
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=63
	// +kubebuilder:validation:Pattern=`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`
	Target string `json:"target"`

	// APIVersion is the version of the OpenChoreo workflow engine adapter API.
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinLength=1
	APIVersion string `json:"apiVersion"`
}

// ClusterWorkflowEngineSpec defines the desired state of ClusterWorkflowEngine.
type ClusterWorkflowEngineSpec struct {
	// WorkflowPlaneRef identifies the ClusterWorkflowPlane where the adapter route is configured.
	// +kubebuilder:validation:Required
	WorkflowPlaneRef ClusterWorkflowPlaneRef `json:"workflowPlaneRef"`

	// Type identifies whether the engine runs inside Kubernetes or is external.
	// +kubebuilder:validation:Enum=Internal;External
	// +kubebuilder:validation:Required
	Type string `json:"type"`

	// Adapter identifies the workflow engine adapter and its API version.
	// +kubebuilder:validation:Required
	Adapter ClusterWorkflowEngineAdapter `json:"adapter"`
}

// ClusterWorkflowEngineStatus defines the observed state of ClusterWorkflowEngine.
type ClusterWorkflowEngineStatus struct {
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Cluster,shortName=cwe;cwes

// ClusterWorkflowEngine is the Schema for the clusterworkflowengines API
type ClusterWorkflowEngine struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   ClusterWorkflowEngineSpec   `json:"spec,omitempty"`
	Status ClusterWorkflowEngineStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// ClusterWorkflowEngineList contains a list of ClusterWorkflowEngine.
type ClusterWorkflowEngineList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ClusterWorkflowEngine `json:"items"`
}

func init() {
	SchemeBuilder.Register(&ClusterWorkflowEngine{}, &ClusterWorkflowEngineList{})
}

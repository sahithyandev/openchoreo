// Copyright 2026 The OpenChoreo Authors
// SPDX-License-Identifier: Apache-2.0

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// ClusterWorkflowEngineSpec defines the desired state of ClusterWorkflowEngine.
type ClusterWorkflowEngineSpec struct {
	// Type identifies whether the engine runs inside Kubernetes or is external.
	// +kubebuilder:validation:Enum=Internal;External
	// +kubebuilder:validation:Required
	Type string `json:"type"`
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

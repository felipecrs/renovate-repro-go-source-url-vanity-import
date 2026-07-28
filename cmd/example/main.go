package main

import (
	"fmt"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

func main() {
	// Touch a few types so these modules stay in go.mod after tidy.
	_ = corev1.Pod{}
	_ = metav1.ObjectMeta{}
	_ = kubernetes.Clientset{}
	_ = rest.Config{}
	fmt.Println("k8s.io vanity-import repro")
}

/*
Copyright 2025.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package controller

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net/http"

	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"

	identityv1 "github.com/mlajkim/athenz-syncer/api/v1"
)

// AthenzSyncerReconciler reconciles a AthenzSyncer object
type AthenzSyncerReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=identity.ajktown.com,resources=athenzsyncers,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=identity.ajktown.com,resources=athenzsyncers/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=identity.ajktown.com,resources=athenzsyncers/finalizers,verbs=update

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
// TODO(user): Modify the Reconcile function to compare the state specified by
// the AthenzSyncer object against the actual cluster state, and then
// perform operations to make the cluster state reflect the state specified by
// the user.
//
// For more details, check Reconcile and its Result here:
// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.22.4/pkg/reconcile
func (r *AthenzSyncerReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx)

	var syncer identityv1.AthenzSyncer
	if err := r.Get(ctx, req.NamespacedName, &syncer); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	targetDomain := syncer.Spec.AthenzDomain
	zmsURL := syncer.Spec.ZMSURL

	log.Info("Reconciling AthenzSyncer ...", "AthenzSyncer", req.NamespacedName, "Target", targetDomain, "URL", zmsURL)

	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}
	httpClient := &http.Client{Transport: tr}

	fullURL := fmt.Sprintf("%s/domain/%s", zmsURL, targetDomain)

	resp, err := httpClient.Get(fullURL)
	if err != nil {
		log.Error(err, "🔥 Failed to connect to Athenz Server")
	} else {
		defer resp.Body.Close()
		bodyBytes, _ := io.ReadAll(resp.Body)
		bodyString := string(bodyBytes)

		// if response is 200
		if resp.StatusCode == 200 {
			preview := bodyString
			if len(bodyString) > 200 {
				preview = bodyString[:200] + "..."
			}
			log.Info("✅ Athenz Response OK!", "StatusCode", resp.StatusCode, "Data", preview)
		} else {
			log.Info("⚠️ Athenz Returned Error", "StatusCode", resp.StatusCode)
		}
	}

	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *AthenzSyncerReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&identityv1.AthenzSyncer{}).
		Named("athenzsyncer").
		Complete(r)
}

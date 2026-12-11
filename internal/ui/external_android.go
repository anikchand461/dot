//go:build android

package ui

import (
	"strings"

	"gioui.org/app"
	"git.wow.st/gmp/jni"
)

// openOnAndroid opens a web link in the browser, with an Intent
// (ACTION_VIEW). Files and folders have no such place to open on Android,
// so those are left alone.
func openOnAndroid(target string) bool {
	if !strings.HasPrefix(target, "http://") && !strings.HasPrefix(target, "https://") {
		return true
	}
	go jni.Do(jni.JVMFor(app.JavaVM()), func(env jni.Env) error {
		uriCls := jni.FindClass(env, "android/net/Uri")
		uri, err := jni.CallStaticObjectMethod(env, uriCls,
			jni.GetStaticMethodID(env, uriCls, "parse", "(Ljava/lang/String;)Landroid/net/Uri;"),
			jni.Value(jni.JavaString(env, target)))
		if err != nil {
			return err
		}
		intentCls := jni.FindClass(env, "android/content/Intent")
		intent, err := jni.NewObject(env, intentCls,
			jni.GetMethodID(env, intentCls, "<init>", "(Ljava/lang/String;Landroid/net/Uri;)V"),
			jni.Value(jni.JavaString(env, "android.intent.action.VIEW")), jni.Value(uri))
		if err != nil {
			return err
		}
		const flagNewTask = 0x10000000 // Intent.FLAG_ACTIVITY_NEW_TASK: started from the app's context
		if _, err := jni.CallObjectMethod(env, intent,
			jni.GetMethodID(env, intentCls, "addFlags", "(I)Landroid/content/Intent;"), jni.Value(flagNewTask)); err != nil {
			return err
		}
		ctx := jni.Object(app.AppContext())
		return jni.CallVoidMethod(env, ctx,
			jni.GetMethodID(env, jni.GetObjectClass(env, ctx), "startActivity", "(Landroid/content/Intent;)V"),
			jni.Value(intent))
	})
	return true
}

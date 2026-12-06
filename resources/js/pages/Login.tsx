import { Form } from '@inertiajs/react';

export default function Login() {
    return (
        <div className="flex min-h-screen items-center justify-center bg-white px-6 text-[#1b1b18]">
            <main className="w-full max-w-sm">
                <h1 className="mb-6 text-lg font-medium">Log in</h1>
                <Form action="/login" method="post">
                    {({ errors, processing }) => (
                        <div className="flex flex-col gap-4">
                            <div>
                                <label htmlFor="email" className="mb-1 block text-sm text-[#706f6c]">
                                    Email
                                </label>
                                <input
                                    id="email"
                                    type="email"
                                    name="email"
                                    required
                                    autoFocus
                                    className="w-full rounded-md border border-[#1b1b18]/20 px-3 py-2 text-sm"
                                />
                                {errors.email && <p className="mt-1 text-sm text-red-600">{errors.email}</p>}
                            </div>

                            <div>
                                <label htmlFor="password" className="mb-1 block text-sm text-[#706f6c]">
                                    Password
                                </label>
                                <input
                                    id="password"
                                    type="password"
                                    name="password"
                                    required
                                    className="w-full rounded-md border border-[#1b1b18]/20 px-3 py-2 text-sm"
                                />
                                {errors.password && <p className="mt-1 text-sm text-red-600">{errors.password}</p>}
                            </div>

                            <label className="flex items-center gap-2 text-sm text-[#706f6c]">
                                <input type="checkbox" name="remember" />
                                Remember me
                            </label>

                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-md bg-[#1b1b18] px-4 py-2 text-sm font-medium text-white disabled:opacity-50"
                            >
                                Log in
                            </button>
                        </div>
                    )}
                </Form>
            </main>
        </div>
    );
}

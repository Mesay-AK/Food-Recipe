/* eslint-disable */
import * as types from './graphql';
import type { TypedDocumentNode as DocumentNode } from '@graphql-typed-document-node/core';

/**
 * Map of all GraphQL operations in the project.
 *
 * This map has several performance disadvantages:
 * 1. It is not tree-shakeable, so it will include all operations in the project.
 * 2. It is not minifiable, so the string of a GraphQL query will be multiple times inside the bundle.
 * 3. It does not support dead code elimination, so it will add unused operations.
 *
 * Therefore it is highly recommended to use the babel or swc plugin for production.
 * Learn more about it here: https://the-guild.dev/graphql/codegen/plugins/presets/preset-client#reducing-bundle-size
 */
type Documents = {
    "query MyPurchases {\n  purchases(where: {status: {_eq: \"success\"}}, order_by: [{created_at: desc}]) {\n    id\n    recipe {\n      ...RecipeSummaryFields\n    }\n  }\n}\n\nquery HasPurchased($recipeId: Int!) {\n  purchases(\n    where: {recipe_id: {_eq: $recipeId}, status: {_eq: \"success\"}}\n    limit: 1\n  ) {\n    id\n  }\n}": typeof types.MyPurchasesDocument,
    "fragment RecipeSummaryFields on recipes {\n  id\n  user_id\n  title\n  description\n  prep_minutes\n  cook_minutes\n  total_minutes\n  servings\n  calories\n  difficulty\n  price\n  rating_average\n  rating_count\n  recipe_images {\n    id\n    image_url\n    is_featured\n  }\n  recipe_tags {\n    tag\n  }\n}\n\nquery RecipeList($where: recipes_bool_exp, $limit: Int = 24) {\n  recipes(\n    where: $where\n    order_by: [{rating_average: desc_nulls_last}, {rating_count: desc}]\n    limit: $limit\n  ) {\n    ...RecipeSummaryFields\n  }\n}\n\nquery RecipeById($id: Int!) {\n  recipes_by_pk(id: $id) {\n    ...RecipeSummaryFields\n    recipe_ingredients(order_by: [{position: asc}]) {\n      id\n      position\n      name\n      quantity\n      unit\n      note\n    }\n    recipe_steps(order_by: [{position: asc}]) {\n      id\n      position\n      instruction\n      duration_minutes\n    }\n  }\n}\n\nquery RecipesByIds($ids: [Int!]!) {\n  recipes(where: {id: {_in: $ids}}, order_by: [{created_at: desc}]) {\n    ...RecipeSummaryFields\n  }\n}\n\nquery MyRecipes($userId: String!) {\n  recipes(where: {user_id: {_eq: $userId}}, order_by: [{created_at: desc}]) {\n    ...RecipeSummaryFields\n  }\n}": typeof types.RecipeSummaryFieldsFragmentDoc,
};
const documents: Documents = {
    "query MyPurchases {\n  purchases(where: {status: {_eq: \"success\"}}, order_by: [{created_at: desc}]) {\n    id\n    recipe {\n      ...RecipeSummaryFields\n    }\n  }\n}\n\nquery HasPurchased($recipeId: Int!) {\n  purchases(\n    where: {recipe_id: {_eq: $recipeId}, status: {_eq: \"success\"}}\n    limit: 1\n  ) {\n    id\n  }\n}": types.MyPurchasesDocument,
    "fragment RecipeSummaryFields on recipes {\n  id\n  user_id\n  title\n  description\n  prep_minutes\n  cook_minutes\n  total_minutes\n  servings\n  calories\n  difficulty\n  price\n  rating_average\n  rating_count\n  recipe_images {\n    id\n    image_url\n    is_featured\n  }\n  recipe_tags {\n    tag\n  }\n}\n\nquery RecipeList($where: recipes_bool_exp, $limit: Int = 24) {\n  recipes(\n    where: $where\n    order_by: [{rating_average: desc_nulls_last}, {rating_count: desc}]\n    limit: $limit\n  ) {\n    ...RecipeSummaryFields\n  }\n}\n\nquery RecipeById($id: Int!) {\n  recipes_by_pk(id: $id) {\n    ...RecipeSummaryFields\n    recipe_ingredients(order_by: [{position: asc}]) {\n      id\n      position\n      name\n      quantity\n      unit\n      note\n    }\n    recipe_steps(order_by: [{position: asc}]) {\n      id\n      position\n      instruction\n      duration_minutes\n    }\n  }\n}\n\nquery RecipesByIds($ids: [Int!]!) {\n  recipes(where: {id: {_in: $ids}}, order_by: [{created_at: desc}]) {\n    ...RecipeSummaryFields\n  }\n}\n\nquery MyRecipes($userId: String!) {\n  recipes(where: {user_id: {_eq: $userId}}, order_by: [{created_at: desc}]) {\n    ...RecipeSummaryFields\n  }\n}": types.RecipeSummaryFieldsFragmentDoc,
};

/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 *
 *
 * @example
 * ```ts
 * const query = graphql(`query GetUser($id: ID!) { user(id: $id) { name } }`);
 * ```
 *
 * The query argument is unknown!
 * Please regenerate the types.
 */
export function graphql(source: string): unknown;

/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "query MyPurchases {\n  purchases(where: {status: {_eq: \"success\"}}, order_by: [{created_at: desc}]) {\n    id\n    recipe {\n      ...RecipeSummaryFields\n    }\n  }\n}\n\nquery HasPurchased($recipeId: Int!) {\n  purchases(\n    where: {recipe_id: {_eq: $recipeId}, status: {_eq: \"success\"}}\n    limit: 1\n  ) {\n    id\n  }\n}"): (typeof documents)["query MyPurchases {\n  purchases(where: {status: {_eq: \"success\"}}, order_by: [{created_at: desc}]) {\n    id\n    recipe {\n      ...RecipeSummaryFields\n    }\n  }\n}\n\nquery HasPurchased($recipeId: Int!) {\n  purchases(\n    where: {recipe_id: {_eq: $recipeId}, status: {_eq: \"success\"}}\n    limit: 1\n  ) {\n    id\n  }\n}"];
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "fragment RecipeSummaryFields on recipes {\n  id\n  user_id\n  title\n  description\n  prep_minutes\n  cook_minutes\n  total_minutes\n  servings\n  calories\n  difficulty\n  price\n  rating_average\n  rating_count\n  recipe_images {\n    id\n    image_url\n    is_featured\n  }\n  recipe_tags {\n    tag\n  }\n}\n\nquery RecipeList($where: recipes_bool_exp, $limit: Int = 24) {\n  recipes(\n    where: $where\n    order_by: [{rating_average: desc_nulls_last}, {rating_count: desc}]\n    limit: $limit\n  ) {\n    ...RecipeSummaryFields\n  }\n}\n\nquery RecipeById($id: Int!) {\n  recipes_by_pk(id: $id) {\n    ...RecipeSummaryFields\n    recipe_ingredients(order_by: [{position: asc}]) {\n      id\n      position\n      name\n      quantity\n      unit\n      note\n    }\n    recipe_steps(order_by: [{position: asc}]) {\n      id\n      position\n      instruction\n      duration_minutes\n    }\n  }\n}\n\nquery RecipesByIds($ids: [Int!]!) {\n  recipes(where: {id: {_in: $ids}}, order_by: [{created_at: desc}]) {\n    ...RecipeSummaryFields\n  }\n}\n\nquery MyRecipes($userId: String!) {\n  recipes(where: {user_id: {_eq: $userId}}, order_by: [{created_at: desc}]) {\n    ...RecipeSummaryFields\n  }\n}"): (typeof documents)["fragment RecipeSummaryFields on recipes {\n  id\n  user_id\n  title\n  description\n  prep_minutes\n  cook_minutes\n  total_minutes\n  servings\n  calories\n  difficulty\n  price\n  rating_average\n  rating_count\n  recipe_images {\n    id\n    image_url\n    is_featured\n  }\n  recipe_tags {\n    tag\n  }\n}\n\nquery RecipeList($where: recipes_bool_exp, $limit: Int = 24) {\n  recipes(\n    where: $where\n    order_by: [{rating_average: desc_nulls_last}, {rating_count: desc}]\n    limit: $limit\n  ) {\n    ...RecipeSummaryFields\n  }\n}\n\nquery RecipeById($id: Int!) {\n  recipes_by_pk(id: $id) {\n    ...RecipeSummaryFields\n    recipe_ingredients(order_by: [{position: asc}]) {\n      id\n      position\n      name\n      quantity\n      unit\n      note\n    }\n    recipe_steps(order_by: [{position: asc}]) {\n      id\n      position\n      instruction\n      duration_minutes\n    }\n  }\n}\n\nquery RecipesByIds($ids: [Int!]!) {\n  recipes(where: {id: {_in: $ids}}, order_by: [{created_at: desc}]) {\n    ...RecipeSummaryFields\n  }\n}\n\nquery MyRecipes($userId: String!) {\n  recipes(where: {user_id: {_eq: $userId}}, order_by: [{created_at: desc}]) {\n    ...RecipeSummaryFields\n  }\n}"];

export function graphql(source: string) {
  return (documents as any)[source] ?? {};
}

export type DocumentType<TDocumentNode extends DocumentNode<any, any>> = TDocumentNode extends DocumentNode<  infer TType,  any>  ? TType  : never;
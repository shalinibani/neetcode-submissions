/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func rightSideView(root *TreeNode) []int {
    var res []int

	if root == nil{
		return res
	}

	q := []*TreeNode{root}

	for len(q) > 0{
		levelSize := len(q)
		

		for i := 0; i<levelSize; i++{
			 n := q[i]

			 if i == levelSize -1{
				res = append(res, q[levelSize-1].Val)
			 }

			if n.Left != nil{
				q = append(q,n.Left)
			}

			if n.Right != nil{
				q = append(q, n.Right)
			}

		}

		q = q[levelSize:]
	}

	return res 
}

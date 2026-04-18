package web

// SeedSample 预置数据：2 个用户、共 3 条记录。
// 演示：不同用户/记录彼此独立；同一记录内环节顺序、字段、消失等特性保持不变。
func SeedSample(s *Store) {
	s.SetCoreFields([]string{"负责人", "进度"})

	// 用户 1：两条记录
	u1 := NewUser("u1")
	s.AddUser(u1)

	r1 := NewRecord("r1")
	u1.AddRecord(r1)
	r1.AddStage(&Stage{
		ID: "s1", Name: "立项", Order: 1,
		Items: []Item{
			{ContentID: "c1", Order: 1, Info: map[string]interface{}{"负责人": "张三", "预算": 100000, "部门": "研发"}},
			{ContentID: "c2", Order: 2, Info: map[string]interface{}{"负责人": "李四", "预算": 50000}},
			{ContentID: "c3", Order: 3, Info: map[string]interface{}{"负责人": "王五"}},
			{ContentID: "c4", Order: 4, Info: map[string]interface{}{"负责人": "赵六", "备注": "待评估"}},
		},
	})
	r1.AddStage(&Stage{
		ID: "s2", Name: "评审", Order: 2,
		Items: []Item{
			{ContentID: "c2", Order: 1, Info: map[string]interface{}{"负责人": "李四", "预算": 55000, "评分": 8.5}},
			{ContentID: "c1", Order: 2, Info: map[string]interface{}{"负责人": "张三", "预算": 110000, "评分": 9.0, "风险": "低"}},
			{ContentID: "c3", Order: 3, Info: map[string]interface{}{"负责人": "王五", "评分": 7.2}},
		},
	})
	r1.AddStage(&Stage{
		ID: "s3", Name: "执行", Order: 3,
		Items: []Item{
			{ContentID: "c1", Order: 1, Info: map[string]interface{}{"负责人": "张三", "进度": "60%", "风险": "低"}},
			{ContentID: "c2", Order: 2, Info: map[string]interface{}{"负责人": "李四", "进度": "40%", "风险": "中"}},
		},
	})

	r2 := NewRecord("r2")
	u1.AddRecord(r2)
	r2.AddStage(&Stage{
		ID: "s1", Name: "初评", Order: 1,
		Items: []Item{
			{ContentID: "x1", Order: 1, Info: map[string]interface{}{"负责人": "Alice", "评分": 7.0}},
			{ContentID: "x2", Order: 2, Info: map[string]interface{}{"负责人": "Bob", "评分": 6.5, "备注": "需补材料"}},
		},
	})
	r2.AddStage(&Stage{
		ID: "s2", Name: "复评", Order: 2,
		Items: []Item{
			{ContentID: "x1", Order: 1, Info: map[string]interface{}{"负责人": "Alice", "评分": 8.2, "进度": "100%"}},
		},
	})

	// 用户 2：一条记录
	u2 := NewUser("u2")
	s.AddUser(u2)

	r3 := NewRecord("r3")
	u2.AddRecord(r3)
	r3.AddStage(&Stage{
		ID: "s1", Name: "准备", Order: 1,
		Items: []Item{
			{ContentID: "t1", Order: 1, Info: map[string]interface{}{"负责人": "Bob", "截止": "2024-05-01"}},
			{ContentID: "t2", Order: 2, Info: map[string]interface{}{"负责人": "Bob"}},
		},
	})
	r3.AddStage(&Stage{
		ID: "s2", Name: "执行", Order: 2,
		Items: []Item{
			{ContentID: "t1", Order: 1, Info: map[string]interface{}{"负责人": "Bob", "进度": "50%"}},
			{ContentID: "t2", Order: 2, Info: map[string]interface{}{"负责人": "Bob", "进度": "20%", "风险": "高"}},
		},
	})
}
